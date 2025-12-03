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

const ServeTag = "urapi:serve"

type Result struct {
	Content     string
	ContentType string
	StatusCode  int
}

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

func (r *Runner) Process(ctx context.Context, resourcePath string, reqCtx RequestContext) (*Result, error) {
	start := time.Now()
	accept := ""
	if a, ok := reqCtx.Headers["Accept"]; ok {
		accept = a
	}
	r.logger.Info("agent starting", "resource", reqCtx.ResourceName, "method", reqCtx.Method, "accept", accept)

	tmpDir, err := os.MkdirTemp("", "urapi-agent-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	resourceName := filepath.Base(reqCtx.ResourceName)
	symlinkPath := filepath.Join(tmpDir, resourceName)
	if err := os.Symlink(resourcePath, symlinkPath); err != nil {
		return nil, fmt.Errorf("failed to create symlink: %w", err)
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

	serveParams := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"filename": map[string]interface{}{
				"type":        "string",
				"description": "The filename in the working directory to serve as the response",
			},
			"content_type": map[string]interface{}{
				"type":        "string",
				"description": "Optional Content-Type header for the response (e.g., 'application/json', 'text/html')",
			},
			"status_code": map[string]interface{}{
				"type":        "integer",
				"description": "Optional HTTP status code for the response (default: 200)",
			},
		},
		"required": []string{"filename"},
	}

	serveTool := func(ctx context.Context, attrs agent.Attributes, arguments string) (string, error) {
		var args struct {
			Filename    string `json:"filename"`
			ContentType string `json:"content_type"`
			StatusCode  int    `json:"status_code"`
		}
		if err := json.Unmarshal([]byte(arguments), &args); err != nil {
			return "", fmt.Errorf("failed to parse arguments: %w", err)
		}

		filePath := filepath.Join(tmpDir, args.Filename)
		data, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Sprintf("error: failed to read file %s: %v", args.Filename, err), nil
		}

		r.logger.Debug("serve tool called", "filename", args.Filename, "content_type", args.ContentType, "status_code", args.StatusCode)

		attrs.Tag(ServeTag)
		attrs["data"] = string(data)
		if args.ContentType != "" {
			attrs["content_type"] = args.ContentType
		}
		if args.StatusCode > 0 {
			attrs["status_code"] = fmt.Sprintf("%d", args.StatusCode)
		}

		return "serving file", nil
	}

	ts.AddAttributesTool("serve", "Serve a file directly as the HTTP response. Use this to return file contents with custom Content-Type and status code.", serveParams, serveTool)

	ts.Add("generate_image", "Generate an image using AI and save it to a file", GenerateImageParams(), GenerateImageTool(r.apiKey, tmpDir))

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
	var serveMsg *agent.Message
	err = agent.RunUntil(ctx, a, func(ctx context.Context, m *agent.Message) bool {
		if m == nil {
			return false
		}
		if m.Role == agent.RoleAssistant {
			steps++
		}
		if m.HasTag(ServeTag) {
			serveMsg = m
			return true
		}
		return m.Role == agent.RoleAssistant && !m.HasToolCalls()
	})
	if err != nil {
		r.logger.Info("agent failed", "resource", reqCtx.ResourceName, "duration_ms", time.Since(start).Milliseconds(), "steps", steps, "error", err)
		return nil, fmt.Errorf("agent run failed: %w", err)
	}

	if serveMsg != nil {
		result := &Result{
			Content: serveMsg.Attributes["data"],
		}
		if ct, ok := serveMsg.Attributes["content_type"]; ok {
			result.ContentType = ct
		}
		if sc, ok := serveMsg.Attributes["status_code"]; ok {
			fmt.Sscanf(sc, "%d", &result.StatusCode)
		}
		r.logger.Info("agent finished (serve)", "resource", reqCtx.ResourceName, "duration_ms", time.Since(start).Milliseconds(), "steps", steps)
		return result, nil
	}

	msgs := a.Messages()
	if len(msgs) == 0 {
		return nil, fmt.Errorf("no messages from agent")
	}

	lastMsg := msgs[len(msgs)-1]
	content, err := lastMsg.Content(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get content: %w", err)
	}

	r.logger.Info("agent finished", "resource", reqCtx.ResourceName, "duration_ms", time.Since(start).Milliseconds(), "steps", steps)
	return &Result{Content: content}, nil
}

func buildSystemPrompt() string {
	return `You are an agent operating as a Universal Resource API. Your purpose is to interpret requests and produce appropriate responses by transforming or querying stored resources.

You have access to these tools:

1. bash - Execute commands in the working directory to:
   - Read and examine the resource file
   - Transform data between formats (use tools like jq, python, etc.)
   - Generate output files in the requested format

2. generate_image - Generate an image using AI:
   - prompt: Detailed description of the image to generate (required)
   - filename: Where to save the generated PNG image (required)

3. serve - Return a file directly as the HTTP response. Use this when you want precise control over the response:
   - filename: The file to serve (required)
   - content_type: Set the Content-Type header (e.g., 'application/json', 'text/html', 'image/png')
   - status_code: Set the HTTP status code (e.g., 404, 201, 500)
   
   The serve tool reads the file and returns its contents directly to the client, bypassing any text processing. This is essential for binary files or when you need exact byte-for-byte output.

For web browser User-Agents, provide a user-friendly html response rather than raw data. Keep it simple, but style and format for a human. For example, create tables for CSV/TSV data, syntax highlight code files, and render images.

If you don't use the serve tool, your final text response will be served directly to the client. Output ONLY the transformed/requested content - no explanations, no markdown formatting, no code blocks.`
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
