## Unity MCP Sever

### Setup

```bash

go mod init unity-mcp-server
# GeminiのSDKをインストール
go get google.golang.org/genai

# mcp server
go get github.com/modelcontextprotocol/go-sdk@v1.2.0 

got mod tidy

# build
go build -o unity-mcp-server main.go

```


