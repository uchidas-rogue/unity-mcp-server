package mcp_server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"unity-mcp-server/gemini"
	"unity-mcp-server/unity"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// askGeminiArgs defines the input arguments for the ask_gemini tool.
type askGeminiArgs struct {
	Prompt string `json:"prompt"`
}

// Server is the MCP server.
type Server struct {
	mcpServer    *mcp.Server
	geminiClient *gemini.Client
}

// NewServer creates a new MCP server.
func NewServer(geminiClient *gemini.Client) (*Server, error) {
	s := &Server{
		geminiClient: geminiClient,
	}

	server := mcp.NewServer(&mcp.Implementation{Name: "Unity-Gemini-Server", Version: "1.0.0"}, nil)

	// Read tool configuration from file
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get user home directory: %w", err)
	}
	repoPath := filepath.Join(homeDir, "Projects", "unity-mcp-server")
	configData, err := os.ReadFile(filepath.Join(repoPath, "tool_config.json"))
	if err != nil {
		return nil, fmt.Errorf("failed to read tool config: %w", err)
	}
	var config map[string]string
	if err := json.Unmarshal(configData, &config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal tool config: %w", err)
	}

	tool := &mcp.Tool{
		Name:        config["tool_name"],
		Description: config["description"],
	}

	mcp.AddTool(server, tool, s.toolHandler)
	s.mcpServer = server

	return s, nil
}

// Run starts the MCP server.
func (s *Server) Run(ctx context.Context) error {
	log.Println("Go MCP Server: Ready")
	return s.mcpServer.Run(ctx, &mcp.StdioTransport{})
}

func (s *Server) toolHandler(ctx context.Context, req *mcp.CallToolRequest, args askGeminiArgs) (*mcp.CallToolResult, any, error) {
	if args.Prompt == "" {
		return &mcp.CallToolResult{
			Content: []mcp.Content{&mcp.TextContent{Text: "Prompt is empty."}},
		}, nil, nil
	}

	// Attempt to get view image from Unity
	err := unity.GetViewImage()
	if err != nil {
		log.Printf("Could not get view image from Unity: %v. Falling back to text-only.", err)
	}

	currentData := unity.CurrentUnityData()
	var responseText string

	if currentData.ImageData != "" {
		// Image is available, use multimodal generation
		log.Println("Image data found, generating content with image.")
		fullPrompt, err := s.buildPrompt(args.Prompt)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to build prompt: %w", err)
		}
		responseText, err = s.geminiClient.GenerateContentWithImage(ctx, fullPrompt, "image/png", currentData.ImageData)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to generate content with image: %w", err)
		}
	} else {
		// No image, use text-based generation
		log.Println("No image data, generating content with text only.")
		fullPrompt, err := s.buildPrompt(args.Prompt)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to build prompt: %w", err)
		}

		responseText, err = s.geminiClient.GenerateContent(ctx, fullPrompt)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to generate content: %w", err)
		}
	}

	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: responseText},
		},
	}, nil, nil
}

func (s *Server) buildPrompt(userPrompt string) (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get user home directory: %w", err)
	}
	repoPath := filepath.Join(homeDir, "Projects", "unity-mcp-server")
	template, err := os.ReadFile(filepath.Join(repoPath, "prompt_template.md"))
	if err != nil {
		return "", fmt.Errorf("failed to read prompt template: %w", err)
	}

	err = unity.GetHierarchy()
	if err != nil {
		return "", fmt.Errorf("failed to get hierarchy: %w", err)
	}

	err = unity.GetLog()
	if err != nil {
		return "", fmt.Errorf("failed to get log: %w", err)
	}

	currentData := unity.CurrentUnityData()
	fullPrompt := string(template)
	fullPrompt = strings.Replace(fullPrompt, "{{.Hierarchy}}", currentData.Hierarchy, 1)
	fullPrompt = strings.Replace(fullPrompt, "{{.SelectedName}}", currentData.SelectedObject.Name, 1)
	fullPrompt = strings.Replace(fullPrompt, "{{.Tag}}", currentData.SelectedObject.Tag, 1)
	fullPrompt = strings.Replace(fullPrompt, "{{.Layer}}", currentData.SelectedObject.Layer, 1)
	fullPrompt = strings.Replace(fullPrompt, "{{.Position}}", currentData.SelectedObject.Position, 1)
	fullPrompt = strings.Replace(fullPrompt, "{{.Components}}", strings.Join(currentData.SelectedObject.Components, ", "), 1)
	if len(currentData.Logs) == 0 {
		fullPrompt = strings.Replace(fullPrompt, "{{.Logs}}", "No logs available.", 1)
	} else {
		var logsBuilder strings.Builder
		for _, log := range currentData.Logs {
			logsBuilder.WriteString(fmt.Sprintf("Message: %s, Type: %s\n", log.LogMessage, log.LogType))
		}
		fullPrompt = strings.Replace(fullPrompt, "{{.Logs}}", logsBuilder.String(), 1)
	}
	fullPrompt = strings.Replace(fullPrompt, "{{.UserPrompt}}", userPrompt, 1)

	return fullPrompt, nil
}
