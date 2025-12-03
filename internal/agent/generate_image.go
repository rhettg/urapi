package agent

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

type generateImageArgs struct {
	Prompt   string `json:"prompt"`
	Filename string `json:"filename"`
}

type imageGenerationRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	N      int    `json:"n"`
	Size   string `json:"size"`
}

type imageGenerationResponse struct {
	Data []struct {
		B64JSON string `json:"b64_json"`
	} `json:"data"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func GenerateImageParams() map[string]interface{} {
	return map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"prompt": map[string]interface{}{
				"type":        "string",
				"description": "A detailed description of the image to generate",
			},
			"filename": map[string]interface{}{
				"type":        "string",
				"description": "The filename to save the generated image (should end in .png)",
			},
		},
		"required": []string{"prompt", "filename"},
	}
}

func GenerateImageTool(apiKey string, workDir string) func(ctx context.Context, arguments string) (string, error) {
	return func(ctx context.Context, arguments string) (string, error) {
		var args generateImageArgs
		if err := json.Unmarshal([]byte(arguments), &args); err != nil {
			return "", fmt.Errorf("failed to parse arguments: %w", err)
		}

		reqBody := imageGenerationRequest{
			Model:  "gpt-image-1",
			Prompt: args.Prompt,
			N:      1,
			Size:   "1024x1024",
		}

		jsonBody, err := json.Marshal(reqBody)
		if err != nil {
			return "", fmt.Errorf("failed to marshal request: %w", err)
		}

		req, err := http.NewRequestWithContext(ctx, "POST", "https://api.openai.com/v1/images/generations", bytes.NewReader(jsonBody))
		if err != nil {
			return "", fmt.Errorf("failed to create request: %w", err)
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+apiKey)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return fmt.Sprintf("error: failed to call image API: %v", err), nil
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Sprintf("error: failed to read response: %v", err), nil
		}

		var imgResp imageGenerationResponse
		if err := json.Unmarshal(body, &imgResp); err != nil {
			return fmt.Sprintf("error: failed to parse response: %v", err), nil
		}

		if imgResp.Error != nil {
			return fmt.Sprintf("error: API error: %s", imgResp.Error.Message), nil
		}

		if len(imgResp.Data) == 0 {
			return "error: no image data in response", nil
		}

		imageData, err := base64.StdEncoding.DecodeString(imgResp.Data[0].B64JSON)
		if err != nil {
			return fmt.Sprintf("error: failed to decode image: %v", err), nil
		}

		filePath := filepath.Join(workDir, args.Filename)
		if err := os.WriteFile(filePath, imageData, 0644); err != nil {
			return fmt.Sprintf("error: failed to write image file: %v", err), nil
		}

		return fmt.Sprintf("Image generated and saved to %s", args.Filename), nil
	}
}
