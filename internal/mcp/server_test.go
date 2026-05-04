package mcp

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestServer_Initialize(test *testing.T) {
	// Create a mock tool handler
	tools := &MockToolHandler{}

	// Create server with mock IO
	input := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`
	output := &bytes.Buffer{}

	server := &Server{
		tools:  tools,
		reader: strings.NewReader(input),
		writer: output,
	}

	// Process the message
	server.handle_message([]byte(input))

	// Parse response
	var response Response
	error := json.Unmarshal(output.Bytes(), &response)
	if error != nil {
		test.Fatalf("Failed to parse response: %v", error)
	}

	if response.Error != nil {
		test.Fatalf("Unexpected error: %v", response.Error)
	}

	result, ok := response.Result.(map[string]interface{})
	if !ok {
		test.Fatal("Result is not a map")
	}

	if result["protocolVersion"] != PROTOCOL_VERSION {
		test.Errorf("Expected protocol version %s, got %v", PROTOCOL_VERSION, result["protocolVersion"])
	}

	server_info, ok := result["serverInfo"].(map[string]interface{})
	if !ok {
		test.Fatal("serverInfo is not a map")
	}

	if server_info["name"] != SERVER_NAME {
		test.Errorf("Expected server name %s, got %v", SERVER_NAME, server_info["name"])
	}
}

func TestServer_ToolsList(test *testing.T) {
	tools := &MockToolHandler{
		definitions: []ToolDefinition{
			{
				Name:        "test_tool",
				Description: "A test tool",
				InputSchema: json.RawMessage(`{"type":"object"}`),
			},
		},
	}

	output := &bytes.Buffer{}
	server := &Server{
		tools:  tools,
		writer: output,
	}

	input := `{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`
	server.handle_message([]byte(input))

	var response Response
	error := json.Unmarshal(output.Bytes(), &response)
	if error != nil {
		test.Fatalf("Failed to parse response: %v", error)
	}

	if response.Error != nil {
		test.Fatalf("Unexpected error: %v", response.Error)
	}

	result, ok := response.Result.(map[string]interface{})
	if !ok {
		test.Fatal("Result is not a map")
	}

	tools_list, ok := result["tools"].([]interface{})
	if !ok {
		test.Fatal("tools is not an array")
	}

	if len(tools_list) != 1 {
		test.Errorf("Expected 1 tool, got %d", len(tools_list))
	}
}

func TestServer_ToolsCall(test *testing.T) {
	tools := &MockToolHandler{
		call_result: []ContentBlock{{Type: "text", Text: "test result"}},
	}

	output := &bytes.Buffer{}
	server := &Server{
		tools:  tools,
		writer: output,
	}

	input := `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"test_tool","arguments":{}}}`
	server.handle_message([]byte(input))

	var response Response
	error := json.Unmarshal(output.Bytes(), &response)
	if error != nil {
		test.Fatalf("Failed to parse response: %v", error)
	}

	if response.Error != nil {
		test.Fatalf("Unexpected error: %v", response.Error)
	}

	result, ok := response.Result.(map[string]interface{})
	if !ok {
		test.Fatal("Result is not a map")
	}

	content, ok := result["content"].([]interface{})
	if !ok {
		test.Fatal("content is not an array")
	}

	if len(content) != 1 {
		test.Errorf("Expected 1 content block, got %d", len(content))
	}
}

func TestServer_MethodNotFound(test *testing.T) {
	tools := &MockToolHandler{}

	output := &bytes.Buffer{}
	server := &Server{
		tools:  tools,
		writer: output,
	}

	input := `{"jsonrpc":"2.0","id":4,"method":"unknown/method","params":{}}`
	server.handle_message([]byte(input))

	var response Response
	error := json.Unmarshal(output.Bytes(), &response)
	if error != nil {
		test.Fatalf("Failed to parse response: %v", error)
	}

	if response.Error == nil {
		test.Fatal("Expected error for unknown method")
	}

	if response.Error.Code != ERROR_METHOD_NOT_FOUND {
		test.Errorf("Expected error code %d, got %d", ERROR_METHOD_NOT_FOUND, response.Error.Code)
	}
}

func TestServer_Notification_NoResponse(test *testing.T) {
	tools := &MockToolHandler{}

	output := &bytes.Buffer{}
	server := &Server{
		tools:  tools,
		writer: output,
	}

	// Notification has no ID
	input := `{"jsonrpc":"2.0","method":"notifications/initialized","params":{}}`
	server.handle_message([]byte(input))

	// Should not write any response for notifications
	if output.Len() > 0 {
		test.Errorf("Expected no response for notification, got: %s", output.String())
	}

	// Server should be marked as initialized
	if !server.initialized {
		test.Error("Server should be marked as initialized")
	}
}

// MockToolHandler for testing
type MockToolHandler struct {
	definitions []ToolDefinition
	call_result []ContentBlock
	call_error  error
}

func (mock *MockToolHandler) GetDefinitions() []ToolDefinition {
	return mock.definitions
}

func (mock *MockToolHandler) Call(name string, arguments json.RawMessage) ([]ContentBlock, error) {
	if mock.call_error != nil {
		return nil, mock.call_error
	}
	return mock.call_result, nil
}
