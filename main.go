package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"google.golang.org/genai"
)

var targetModel = "gemini-2.5-flash"

// Input arguments for the ask_gemini tool.
type askGeminiArgs struct {
	Prompt string `json:"prompt"`
}

func main() {
	// ホームディレクトリを基準にしたパスにログファイルを出力
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("ホームディレクトリの取得に失敗しました: %v", err)
	}
	logPath := filepath.Join(homeDir, "Projects", "unity-mcp-server", "mcp-server.log")
	f, err := os.OpenFile(logPath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err == nil {
		defer f.Close()
		log.SetOutput(f)
	}
	log.Println("Go MCP Server: ログ出力開始よ！")

	ctx := context.Background()

	// Create GenAI client
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  os.Getenv("GOOGLE_API_KEY"),
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		log.Fatalf("クライアント作成失敗: %v", err)
	}

	// Create MCP Server
	server := mcp.NewServer(&mcp.Implementation{Name: "Unity-Gemini-Server", Version: "1.0.0"}, nil)

	// Define the MCP Tool
	tool := &mcp.Tool{
		Name:        "ask_gemini",
		Description: "Geminiに質問して回答を得るツールよ。",
	}

	// Define the Tool Handler
	handler := func(ctx context.Context, req *mcp.CallToolRequest, args askGeminiArgs) (*mcp.CallToolResult, any, error) {
		prompt := args.Prompt
		if prompt == "" {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: "プロンプトが空っぽだわ。"}},
			}, nil, nil
		}

		// --- Start GenAI Logic (Corrected based on consistent error theory) ---

		// Theory: Based on compiler errors, `genai.Part` must be a struct with a Text field,
		// and the `Content.Parts` field expects a slice of pointers to it.
		content := []*genai.Content{{
			Parts: []*genai.Part{{Text: prompt}}, // Create a pointer to a Part struct literal
			Role:  "user",
		}}

		resp, err := client.Models.GenerateContent(ctx, targetModel, content, nil)
		if err != nil {
			return nil, nil, fmt.Errorf("APIエラー: %v", err)
		}

		if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: "回答が得られなかったわ..."}},
			}, nil, nil
		}

		// Theory: Based on compiler errors, the response `part` is a pointer to a struct,
		// so we access its `Text` field directly.
		part := resp.Candidates[0].Content.Parts[0]
		responseText := part.Text // Direct field access

		if responseText == "" {
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: "レスポンスからテキストが抽出できなかったわ。"}},
			}, nil, nil
		}
		// --- End GenAI Logic ---

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: responseText},
			},
		}, nil, nil
	}

	// Add the tool to the server
	mcp.AddTool(server, tool, handler)

	// Run the server
	log.Println("Go MCP Server: 起動完了")
	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		log.Fatalf("サーバーエラー: %v", err)
	}
}
