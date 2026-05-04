package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
)

const (
	PROTOCOL_VERSION = "2024-11-05"
	SERVER_NAME      = "docudocu"
	SERVER_VERSION   = "1.0.0"
)

// JSON-RPC message types
type Request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"` // Can be string, number, or null for notifications
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type Response struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id,omitempty"`
	Result  any    `json:"result,omitempty"`
	Error   *Error `json:"error,omitempty"`
}

type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// Standard JSON-RPC error codes
const (
	ERROR_PARSE_ERROR      = -32700
	ERROR_INVALID_REQUEST  = -32600
	ERROR_METHOD_NOT_FOUND = -32601
	ERROR_INVALID_PARAMS   = -32602
	ERROR_INTERNAL_ERROR   = -32603
)

// MCP-specific types
type ServerInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

type Capabilities struct {
	Tools map[string]any `json:"tools"`
}

type InitializeResult struct {
	ProtocolVersion string       `json:"protocolVersion"`
	ServerInfo      ServerInfo   `json:"serverInfo"`
	Capabilities    Capabilities `json:"capabilities"`
}

type ToolsListResult struct {
	Tools []ToolDefinition `json:"tools"`
}

type ToolsCallParams struct {
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments,omitempty"`
}

type ToolsCallResult struct {
	Content []ContentBlock `json:"content"`
	IsError bool           `json:"isError,omitempty"`
}

type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ToolProvider interface for tool operations
type ToolProvider interface {
	GetDefinitions() []ToolDefinition
	Call(name string, arguments json.RawMessage) ([]ContentBlock, error)
}

// Server is the MCP server
type Server struct {
	tools       ToolProvider
	reader      io.Reader
	writer      io.Writer
	mutex       sync.Mutex
	initialized bool
}

func NewServer(tools ToolProvider) *Server {
	return &Server{
		tools:  tools,
		reader: bufio.NewReader(os.Stdin),
		writer: os.Stdout,
	}
}

func (server *Server) Run(context context.Context) error {
	scanner := bufio.NewScanner(server.reader)
	for {
		select {
		case <-context.Done():
			return context.Err()
		default:
			if !scanner.Scan() {
				if error := scanner.Err(); error != nil {
					return fmt.Errorf("read error: %w", error)
				}
				return nil // EOF - clean shutdown
			}

			line := scanner.Bytes()
			if len(line) == 0 {
				continue
			}

			server.handle_message(line)
		}
	}
}

func (server *Server) handle_message(data []byte) {
	var request Request
	if error := json.Unmarshal(data, &request); error != nil {
		server.send_error(nil, ERROR_PARSE_ERROR, "Parse error", error.Error())
		return
	}

	// Check if this is a notification (no ID)
	is_notification := request.ID == nil

	var result any
	var error_response *Error

	switch request.Method {
	case "initialize":
		result, error_response = server.handle_initialize(request.Params)
	case "notifications/initialized":
		// Notification - no response needed
		server.initialized = true
		return
	case "tools/list":
		result, error_response = server.handle_tools_list(request.Params)
	case "tools/call":
		result, error_response = server.handle_tools_call(request.Params)
	default:
		error_response = &Error{
			Code:    ERROR_METHOD_NOT_FOUND,
			Message: fmt.Sprintf("Method not found: %s", request.Method),
		}
	}

	// Don't send response for notifications
	if is_notification {
		return
	}

	if error_response != nil {
		server.send_error(request.ID, error_response.Code, error_response.Message, error_response.Data)
	} else {
		server.send_result(request.ID, result)
	}
}

func (server *Server) handle_initialize(params json.RawMessage) (any, *Error) {
	result := InitializeResult{
		ProtocolVersion: PROTOCOL_VERSION,
		ServerInfo: ServerInfo{
			Name:    SERVER_NAME,
			Version: SERVER_VERSION,
		},
		Capabilities: Capabilities{
			Tools: map[string]any{},
		},
	}
	return result, nil
}

func (server *Server) handle_tools_list(params json.RawMessage) (any, *Error) {
	tools := server.tools.GetDefinitions()
	return ToolsListResult{Tools: tools}, nil
}

func (server *Server) handle_tools_call(params json.RawMessage) (any, *Error) {
	var call_params ToolsCallParams
	if error := json.Unmarshal(params, &call_params); error != nil {
		return nil, &Error{
			Code:    ERROR_INVALID_PARAMS,
			Message: "Invalid params",
			Data:    error.Error(),
		}
	}

	content, error := server.tools.Call(call_params.Name, call_params.Arguments)
	if error != nil {
		return ToolsCallResult{
			Content: []ContentBlock{{Type: "text", Text: error.Error()}},
			IsError: true,
		}, nil
	}

	return ToolsCallResult{Content: content}, nil
}

func (server *Server) send_result(id any, result any) {
	server.send_response(Response{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	})
}

func (server *Server) send_error(id any, code int, message string, data any) {
	server.send_response(Response{
		JSONRPC: "2.0",
		ID:      id,
		Error: &Error{
			Code:    code,
			Message: message,
			Data:    data,
		},
	})
}

func (server *Server) send_response(response Response) {
	server.mutex.Lock()
	defer server.mutex.Unlock()

	data, error := json.Marshal(response)
	if error != nil {
		fmt.Fprintf(os.Stderr, "Error marshaling response: %v\n", error)
		return
	}

	server.writer.Write(data)
	server.writer.Write([]byte("\n"))
}
