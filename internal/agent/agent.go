package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/rhettg/agent"
	"github.com/rhettg/agent/provider/openairesponses"
	"github.com/rhettg/agent/provider/openairesponses/session"
	"github.com/rhettg/agent/tools"
)

type RequestContext struct {
	ResourceName string
	QueryPath    string
	URLPath      string
	Method       string
	Headers      map[string]string
}

type Runner struct {
	logger      *slog.Logger
	apiKey      string
	model       string
	sessionPath string
}

func NewRunner(logger *slog.Logger, sessionPath string) *Runner {
	apiKey := os.Getenv("OPENAI_API_KEY")
	model := os.Getenv("OPENAI_MODEL")
	if model == "" {
		model = "gpt-4o"
	}

	return &Runner{
		logger:      logger,
		apiKey:      apiKey,
		model:       model,
		sessionPath: sessionPath,
	}
}

func (r *Runner) Process(ctx context.Context, resourcePath string, reqCtx RequestContext) (string, error) {
	start := time.Now()
	accept := ""
	if a, ok := reqCtx.Headers["Accept"]; ok {
		accept = a
	}
	r.logger.Info("agent starting", "resource", reqCtx.ResourceName, "method", reqCtx.Method, "accept", accept)

	tmpDir, err := os.MkdirTemp("", "urapi-agent-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	resourceName := filepath.Base(reqCtx.ResourceName)
	symlinkPath := filepath.Join(tmpDir, resourceName)
	if err := os.Symlink(resourcePath, symlinkPath); err != nil {
		return "", fmt.Errorf("failed to create symlink: %w", err)
	}

	ts := tools.New()
	bashParams := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"command": map[string]interface{}{
				"type":        "string",
				"description": "The bash command to execute in the working directory",
			},
		},
		"required": []string{"command"},
	}

	bashTool := func(ctx context.Context, arguments string) (string, error) {
		var args struct {
			Command string `json:"command"`
		}
		if err := json.Unmarshal([]byte(arguments), &args); err != nil {
			return "", fmt.Errorf("failed to parse arguments: %w", err)
		}

		r.logger.Debug("executing bash command", "command", args.Command)

		cmd := exec.CommandContext(ctx, "bash", "-c", args.Command)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Sprintf("error: %v\noutput: %s", err, string(output)), nil
		}

		return string(output), nil
	}

	ts.Add("bash", "Execute bash commands in the working directory", bashParams, bashTool)

	var opts []openairesponses.Option
	opts = append(opts, openairesponses.WithMiddleware(openairesponses.Logger(r.logger)))
	if r.sessionPath != "" {
		ss := session.NewStore(r.sessionPath)
		opts = append(opts, openairesponses.WithMiddleware(ss.Middleware))
	}

	p := openairesponses.New(r.apiKey, r.model, opts...)
	a := agent.New(p, tools.WithTools(ts))

	a.Add(agent.RoleSystem, buildSystemPrompt())
	a.Add(agent.RoleUser, buildUserPrompt(resourceName, reqCtx))

	steps := 0
	err = agent.RunUntil(ctx, a, func(ctx context.Context, m *agent.Message) bool {
		if m == nil {
			return false
		}
		if m.Role == agent.RoleAssistant {
			steps++
		}
		return m.Role == agent.RoleAssistant && !m.HasToolCalls()
	})
	if err != nil {
		r.logger.Info("agent failed", "resource", reqCtx.ResourceName, "duration_ms", time.Since(start).Milliseconds(), "steps", steps, "error", err)
		return "", fmt.Errorf("agent run failed: %w", err)
	}

	msgs := a.Messages()
	if len(msgs) == 0 {
		return "", fmt.Errorf("no messages from agent")
	}

	lastMsg := msgs[len(msgs)-1]
	content, err := lastMsg.Content(ctx)
	if err != nil {
		return "", fmt.Errorf("failed to get content: %w", err)
	}

	r.logger.Info("agent finished", "resource", reqCtx.ResourceName, "duration_ms", time.Since(start).Milliseconds(), "steps", steps)
	return content, nil
}

func buildSystemPrompt() string {
	return `You are an agent operating as a Universal Resource API. Your purpose is to interpret requests and produce appropriate responses by transforming or querying stored resources.

You have access to a bash tool to execute commands. Use it to:
- Read and examine the resource file
- Transform data between formats (use tools like jq, python, etc.)
- Generate output in the requested format

Your final response will be served directly to the client. Output ONLY the transformed/requested content - no explanations, no markdown formatting, no code blocks. Just the raw output.`
}

func buildUserPrompt(resourceName string, reqCtx RequestContext) string {
	queryInfo := ""
	if reqCtx.QueryPath != "" {
		queryInfo = fmt.Sprintf("\nQuery Path: %s", reqCtx.QueryPath)
	}

	accept := ""
	if a, ok := reqCtx.Headers["Accept"]; ok {
		accept = a
	}

	contentType := ""
	if ct, ok := reqCtx.Headers["Content-Type"]; ok {
		contentType = ct
	}

	ua := ""
	if u, ok := reqCtx.Headers["User-Agent"]; ok {
		ua = u
	}

	return fmt.Sprintf(`Serve the following request:

Resource File: %s%s
URL Path: %s
Method: %s
Accept: %s
Original Content-Type: %s
User-Agent: %s

The resource file is available in the current working directory.`,
		resourceName,
		queryInfo,
		reqCtx.URLPath,
		reqCtx.Method,
		accept,
		contentType,
		ua,
	)
}