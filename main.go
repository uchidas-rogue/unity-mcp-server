package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"google.golang.org/genai"
)

// Unityから送られてくるデータの構造
type UnityRequest struct {
	Prompt string `json:"prompt"`
}

// Unityへ返すデータの構造
type UnityResponse struct {
	Text  string `json:"text"`
	Error string `json:"error"`
}

// 使うモデルをここで管理する
var targetModel = "gemini-2.5-flash"

func main() {
	ctx := context.Background()
	client, err := genai.NewClient(ctx, &genai.ClientConfig{
		APIKey:  os.Getenv("GOOGLE_API_KEY"),
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "クライアント作成失敗: %v\n", err)
		return
	}

	fmt.Fprintln(os.Stderr, "Go MCP Server: 起動完了")

	// 最後に、Unityからの入力を待ち受ける関数を呼び出すの！これを忘れないで！
	scanStdin(ctx, client)
}

func scanStdin(ctx context.Context, client *genai.Client) {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		if len(strings.TrimSpace(line)) == 0 {
			continue // 空行は無視
		}

		var req UnityRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			sendResponse("", "JSONパースエラー")
			continue
		}

		if req.Prompt == "" {
			continue // プロンプトが空なら送らない
		}

		// Geminiに問い合わせ
		resp, err := client.Models.GenerateContent(ctx, targetModel, genai.Text(req.Prompt), nil)
		if err != nil {
			sendResponse("", fmt.Sprintf("APIエラー: %v", err))
			// エラーが出たら少し待機して、リトライの嵐を防ぐ
			time.Sleep(2 * time.Second)
			continue
		}

		if len(resp.Candidates) > 0 && len(resp.Candidates[0].Content.Parts) > 0 {
			answer := resp.Candidates[0].Content.Parts[0].Text
			sendResponse(answer, "")
		}
	}
}

func sendResponse(text string, errStr string) {
	res := UnityResponse{Text: text, Error: errStr}
	jsonBytes, _ := json.Marshal(res)
	fmt.Println(string(jsonBytes))
}
