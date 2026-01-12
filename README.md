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
go build -o unity-mcp-server .

```



### check

```bash

go run .

```

```json
{  "jsonrpc": "2.0",  "id": 1,  "method": "initialize",  "params": {    "protocolVersion": "2024-11-05",    "capabilities": {},    "clientInfo": {      "name": "manual-test",      "version": "1.0"    }  }}
```

```json
{ "jsonrpc": "2.0",  "method": "notifications/initialized" }
```

```json
{  "jsonrpc": "2.0",  "id": 2,  "method": "tools/call",  "params": {    "name": "ask_gemini",    "arguments": {      "prompt": "Unityのログに「test」と出力して"    }  }}
```
