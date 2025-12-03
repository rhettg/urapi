package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os/exec"

	"github.com/rhettg/agent/tools"
)

func SetupBashTool(ts *tools.Tools, logger *slog.Logger, tmpDir string) {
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

		logger.Debug("executing bash command", "command", args.Command)

		cmd := exec.CommandContext(ctx, "bash", "-c", args.Command)
		cmd.Dir = tmpDir
		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Sprintf("error: %v\noutput: %s", err, string(output)), nil
		}

		return string(output), nil
	}

	ts.Add("bash", "Execute bash commands in the working directory", bashParams, bashTool)
}
