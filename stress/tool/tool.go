package tool

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/niconiahi/docudocu/internal/db"
	"github.com/niconiahi/docudocu/internal/embedding"
	"github.com/niconiahi/docudocu/internal/mcp"
)

// Stress tests based on Claude Code testing sessions.
// These tests verify search quality against REAL indexed documentation.
//
// To run all: go test -v ./stress/...
// To run one: go test -v ./stress/01_typo_tolerance -run TestTypoTolerance
//
// Prerequisites:
// 1. Indexed Svelte docs: ./docudocu update svelte@5.16.0
// 2. Indexed SvelteKit docs: ./docudocu update sveltekit@2.15.1
//
// IMPORTANT: These tests use the ACTUAL MCP ToolHandler.Call() method.
// This is the exact same code path that Claude uses when calling tools.
// No constants, no shortcuts - real calls only.

// Case defines a query and its expected results
type Case struct {
	Name           string
	Query          string
	MaxTokens      int      // Max tokens for docudocu_get_context (default: 1500)
	MustContain    []string // At least one result MUST contain one of these
	MustNotContain []string // Results should NOT be dominated by these
	Notes          string   // Why this test exists
}

// Run executes a stress test case using the ACTUAL MCP tool handler.
// This is the exact same code path that Claude uses when calling docudocu_get_context.
func Run(t *testing.T, tc Case) {
	t.Helper()

	// Skip if no real data available
	data_dir := os.Getenv("DOCUDOCU_DATA_DIR")
	if data_dir == "" {
		home, _ := os.UserHomeDir()
		data_dir = filepath.Join(home, ".docudocu")
	}

	// Database is in db/ subdirectory as .sqlite
	db_path := filepath.Join(data_dir, "db", "docudocu.sqlite")
	if _, err := os.Stat(db_path); os.IsNotExist(err) {
		t.Skipf("Skipping stress test - no database at %s", db_path)
	}

	// Check Ollama is running
	ollama := embedding.NewOllamaClient()
	if err := ollama.Ping(context.Background()); err != nil {
		t.Skip("Skipping stress test - Ollama not running")
	}

	// Open real database (uses DOCUDOCU_DATA_DIR env)
	os.Setenv("DOCUDOCU_DATA_DIR", data_dir)
	database, err := db.Open()
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	defer database.Close()

	// Create the REAL MCP ToolHandler - this is what the MCP server uses
	handler := mcp.NewToolHandler(database, ollama)

	if handler.IndexedTargetCount() == 0 {
		t.Skip("No indexes available")
	}

	t.Logf("Query: %q (using real MCP tool handler)", tc.Query)

	// Build arguments for docudocu_get_context - EXACTLY as Claude would call it
	max_tokens := tc.MaxTokens
	if max_tokens <= 0 {
		max_tokens = 1500
	}

	args := struct {
		Query     string `json:"query"`
		MaxTokens int    `json:"max_tokens"`
	}{
		Query:     tc.Query,
		MaxTokens: max_tokens,
	}

	args_json, err := json.Marshal(args)
	if err != nil {
		t.Fatalf("Failed to marshal arguments: %v", err)
	}

	// Call the REAL tool handler - this is the exact code path Claude uses
	result, err := handler.Call("docudocu_get_context", args_json)
	if err != nil {
		t.Fatalf("Tool call failed: %v", err)
	}

	if len(result) == 0 {
		t.Logf("Got empty result")
		return
	}

	// Extract text from result (MCP ContentBlock format)
	response_text := result[0].Text
	t.Logf("Response length: %d chars", len(response_text))

	// Log the response for debugging (truncated)
	preview := response_text
	if len(preview) > 500 {
		preview = preview[:500] + "..."
	}
	t.Logf("Response preview:\n%s", preview)

	// Check MustContain - ALL terms must be present
	if len(tc.MustContain) > 0 {
		var missing []string
		for _, required := range tc.MustContain {
			if strings.Contains(strings.ToLower(response_text), strings.ToLower(required)) {
				t.Logf("Found required term %q in response", required)
			} else {
				missing = append(missing, required)
			}
		}
		if len(missing) > 0 {
			t.Errorf("Missing required terms: %v", missing)
		}
	}

	// Check MustNotContain
	for _, forbidden := range tc.MustNotContain {
		// Count occurrences - we don't want the response dominated by this term
		count := strings.Count(strings.ToLower(response_text), strings.ToLower(forbidden))
		if count > 5 {
			t.Errorf("Response contains too many instances of unwanted term %q (%d occurrences)", forbidden, count)
		}
	}
}
