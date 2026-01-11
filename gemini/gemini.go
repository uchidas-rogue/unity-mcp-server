package gemini

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"

	"google.golang.org/genai"
)

const targetModel = "gemini-2.5-flash"

// Client is a wrapper around the genai.Client.
type Client struct {
	genaiClient *genai.Client
}

// NewClient creates a new Gemini client.
func NewClient(ctx context.Context) (*Client, error) {
	genaiClient, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  os.Getenv("GOOGLE_API_KEY"),
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create GenAI client: %w", err)
	}
	return &Client{genaiClient: genaiClient}, nil
}

// GenerateContent generates content using the Gemini model.
func (c *Client) GenerateContent(ctx context.Context, prompt string) (string, error) {
	content := []*genai.Content{{
		Parts: []*genai.Part{{Text: prompt}},
		Role:  "user",
	}}

	resp, err := c.genaiClient.Models.GenerateContent(ctx, targetModel, content, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate content: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no response candidates found")
	}

	part := resp.Candidates[0].Content.Parts[0]
	responseText := part.Text
	if responseText == "" {
		return "", fmt.Errorf("extracted text from response is empty")
	}

	return responseText, nil
}

// GenerateContentWithImage generates content using the Gemini model with an image.
func (c *Client) GenerateContentWithImage(ctx context.Context, prompt string, mimeType string, imageB64Data string) (string, error) {
	imageBytes, err := base64.StdEncoding.DecodeString(imageB64Data)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64 image: %w", err)
	}

	content := []*genai.Content{{
		Parts: []*genai.Part{
			{Text: prompt},
			{InlineData: &genai.Blob{MIMEType: mimeType, Data: imageBytes}},
		},
		Role: "user",
	}}

	resp, err := c.genaiClient.Models.GenerateContent(ctx, targetModel, content, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate content with image: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no response candidates found")
	}

	part := resp.Candidates[0].Content.Parts[0]
	responseText := part.Text
	if responseText == "" {
		return "", fmt.Errorf("extracted text from response is empty")
	}

	return responseText, nil
}
