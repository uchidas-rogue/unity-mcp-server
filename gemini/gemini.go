package gemini

import (
	"context"
	"encoding/base64"
	"fmt"
	"log"
	"os"
	"unity-mcp-server/unity"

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

// get all models
func (c *Client) GetModels(ctx context.Context) error {
	page, err := c.genaiClient.Models.List(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to list models: %w", err)
	}
	var models []*genai.Model
	for model := range page.Items {
		models = append(models, page.Items[model])
	}

	if err != nil {
		return fmt.Errorf("failed to list models: %w", err)
	}
	for _, model := range models {
		log.Printf("Model DisplayName: %s, Name: %s", model.DisplayName, model.Name)
	}
	return nil
}

// GenerateContentWithFunctionCalling generates content using the Gemini model with function calling.
func (c *Client) GenerateContentWithFunctionCalling(ctx context.Context, prompt string) (string, error) {
	// Define the tools
	tools := []*genai.Tool{
		{
			FunctionDeclarations: []*genai.FunctionDeclaration{
				{
					Name:        "get_log",
					Description: "Get logs from Unity.",
				},
				{
					Name:        "get_hierarchy",
					Description: "Get the scene hierarchy from Unity.",
				},
				{
					Name:        "get_view_image",
					Description: "Get the scene or game view png image from Unity.",
				},
				{
					Name:        "out_log",
					Description: "Output a log message to Unity.",
					Parameters: &genai.Schema{
						Type: genai.TypeObject,
						Properties: map[string]*genai.Schema{
							"logMessage": {
								Type:        genai.TypeString,
								Description: "The message to log.",
							},
						},
						Required: []string{"logMessage"},
					},
				},
			},
		},
	}

	content := []*genai.Content{{
		Parts: []*genai.Part{{Text: prompt}},
		Role:  "user",
	}}

	config := &genai.GenerateContentConfig{
		Tools: tools,
	}

	resp, err := c.genaiClient.Models.GenerateContent(ctx, targetModel, content, config)
	if err != nil {
		return "", fmt.Errorf("failed to generate content: %w", err)
	}

	if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no response candidates found")
	}

	part := resp.Candidates[0].Content.Parts[0]
	log.Printf("Received part: %+v", part)

	if part.FunctionCall != nil {
		fc := part.FunctionCall
		log.Printf("Function call: %s, Args: %v", fc.Name, fc.Args)

		var err error
		switch fc.Name {
		case "get_log":
			err = unity.GetLog()
		case "get_hierarchy":
			err = unity.GetHierarchy()
		case "get_view_image":
			err = unity.GetViewImage()
		case "out_log":
			if msg, ok := fc.Args["logMessage"].(string); ok {
				err = unity.OutLog(msg)
			} else {
				err = fmt.Errorf("invalid arguments for out_log")
			}
		default:
			err = fmt.Errorf("unknown function call: %s", fc.Name)
		}

		if err != nil {
			log.Printf("Function call error: %v", err)
			// You might want to return the error or handle it differently
			return "", err
		}
	}

	return part.Text, nil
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
