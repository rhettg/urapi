package agent

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/rhettg/agent"
	"github.com/rhettg/agent/tools"
)

func SetupServeTool(ts *tools.Tools, logger *slog.Logger, tmpDir string) {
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

		logger.Debug("serve tool called", "filename", args.Filename, "content_type", args.ContentType, "status_code", args.StatusCode)

		attrs.Tag(ServeTag)
		attrs["data"] = base64.StdEncoding.EncodeToString(data)
		if args.ContentType != "" {
			attrs["content_type"] = args.ContentType
		}
		if args.StatusCode > 0 {
			attrs["status_code"] = fmt.Sprintf("%d", args.StatusCode)
		}

		return "serving file", nil
	}

	ts.AddAttributesTool("serve", "Serve a file directly as the HTTP response. Use this to return file contents with custom Content-Type and status code.", serveParams, serveTool)
}