# [DOCU-023] MCP: Protocol Handler

## Summary

Implement MCP JSON-RPC protocol handler for stdio transport.

## Context

Claude Code and other MCP clients communicate via JSON-RPC over stdio. This is the protocol layer.

## Acceptance Criteria

- [ ] Read JSON-RPC messages from stdin
- [ ] Write JSON-RPC responses to stdout
- [ ] Handle `initialize` method
- [ ] Handle `tools/list` method
- [ ] Handle `tools/call` method
- [ ] Handle `notifications/initialized` (no response)
- [ ] Proper error responses for unknown methods
- [ ] Graceful shutdown on EOF/SIGTERM

## Technical Notes

### MCP Messages

#### Initialize

```json
{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}
→
{"jsonrpc":"2.0","id":1,"result":{"protocolVersion":"2024-11-05","serverInfo":{"name":"docudocu","version":"1.0.0"},"capabilities":{"tools":{}}}}
```

#### Tools List

```json
{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}
→
{"jsonrpc":"2.0","id":2,"result":{"tools":[...]}}
```

#### Tool Call

```json
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"docudocu_search","arguments":{...}}}
→
{"jsonrpc":"2.0","id":3,"result":{"content":[{"type":"text","text":"..."}]}}
```

### Implementation

```go
type MCPServer struct {
    engine *SearchEngine
}

func (s *MCPServer) run(ctx context.Context) error
func (s *MCPServer) handle_message(msg json.RawMessage) (any, error)
func (s *MCPServer) handle_initialize(params json.RawMessage) (any, error)
func (s *MCPServer) handle_tools_list(params json.RawMessage) (any, error)
func (s *MCPServer) handle_tools_call(params json.RawMessage) (any, error)
```

### Message Loop

```go
func (s *MCPServer) run(ctx context.Context) error {
    scanner := bufio.NewScanner(os.Stdin)
    
    for scanner.Scan() {
        line := scanner.Text()
        
        var msg RPCMessage
        json.Unmarshal([]byte(line), &msg)
        
        result, err := s.handle_message(msg)
        
        if msg.ID != nil { // Request, not notification
            response := RPCResponse{
                JSONRPC: "2.0",
                ID:      msg.ID,
                Result:  result,
            }
            json.NewEncoder(os.Stdout).Encode(response)
        }
    }
    
    return nil
}
```

## Sub-tasks

- [ ] Create `internal/mcp/` package
- [ ] Implement JSON-RPC message parsing
- [ ] Implement message router
- [ ] Implement `initialize` handler
- [ ] Implement `tools/list` handler
- [ ] Implement `tools/call` handler
- [ ] Implement error responses
- [ ] Add graceful shutdown
- [ ] Add unit tests

## Dependencies

- None (protocol layer)

## Labels

`mcp`, `core`

## Estimate

3-4 hours
