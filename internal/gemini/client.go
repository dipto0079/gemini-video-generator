package gemini

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"google.golang.org/genai"
)

type Scene struct {
	Text string `json:"text"`
	// VisualDescription string `json:"visual_description"` // Optional for now
}

func GenerateScript(ctx context.Context, apiKey string, topic string) ([]Scene, error) {
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey: apiKey,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create gemini client: %w", err)
	}

	model := "gemini-1.5-flash"

	prompt := fmt.Sprintf(`
You are a video script generator.
Topic: "%s"
Create a short video script with exactly 3 scenes.
For each scene, provide a short text overlay (max 10 words).
Return ONLY the JSON array.
Example format:
[
  {"text": "Go is fast and simple."},
  {"text": "It has built-in concurrency."},
  {"text": "Great for cloud apps."}
]
`, topic)

	resp, err := client.Models.GenerateContent(ctx, model, genai.Text(prompt), nil)
	if err != nil {
		return nil, fmt.Errorf("failed to generate content: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return nil, fmt.Errorf("no content generated")
	}

	// Extract text from the first part
	var sb strings.Builder
	for _, part := range resp.Candidates[0].Content.Parts {
		sb.WriteString(part.Text)
	}

	responseText := sb.String()
	// Clean up potential markdown code blocks
	responseText = strings.TrimPrefix(responseText, "```json")
	responseText = strings.TrimPrefix(responseText, "```")
	responseText = strings.TrimSuffix(responseText, "```")
	responseText = strings.TrimSpace(responseText)

	var scenes []Scene
	if err := json.Unmarshal([]byte(responseText), &scenes); err != nil {
		return nil, fmt.Errorf("failed to parse json: %w, response: %s", err, responseText)
	}

	return scenes, nil
}
