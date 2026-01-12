package main

import (
	"context"
	"log"
	"os"
	"path/filepath"

	"unity-mcp-server/gemini"
	"unity-mcp-server/mcp_server"
)

func main() {
	// Setup logging
	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("Failed to get user home directory: %v", err)
	}
	repoPath := filepath.Join(homeDir, "Projects", "unity-mcp-server")
	logPath := filepath.Join(repoPath, "mcp-server.log")
	f, err := os.OpenFile(logPath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err == nil {
		defer f.Close()
		log.SetOutput(f)
	}
	log.Println("Go MCP Server: Starting up")

	// Create context
	ctx := context.Background()

	// Create Gemini client
	geminiClient, err := gemini.NewClient(ctx)
	if err != nil {
		log.Fatalf("Failed to create Gemini client: %v", err)
	}

	// Create and run MCP server
	server, err := mcp_server.NewServer(geminiClient)
	if err != nil {
		log.Fatalf("Failed to create MCP server: %v", err)
	}

	if err := server.Run(ctx); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
