package search

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFormatContext_Basic(test *testing.T) {
	results := []SearchResult{
		{
			ChunkID:     "chunk1",
			Score:       0.85,
			FilePath:    "docs/svelte/reactivity.md",
			HeadingPath: []string{"Svelte", "Reactivity", "$state"},
			Anchor:      "state",
			Content:     "The $state rune creates reactive state.",
			HasCode:     false,
			TokenCount:  10,
		},
	}

	config := DefaultFormatConfig()
	formatted := FormatContext(results, "how to use state", "svelte", config)

	if formatted.ResultCount != 1 {
		test.Errorf("expected 1 result, got %d", formatted.ResultCount)
	}

	if formatted.Truncated {
		test.Error("should not be truncated")
	}

	if !strings.Contains(formatted.Context, "Svelte > Reactivity > $state") {
		test.Errorf("expected heading path in context, got: %s", formatted.Context)
	}

	if !strings.Contains(formatted.Context, "docs/svelte/reactivity.md#state") {
		test.Errorf("expected citation in context, got: %s", formatted.Context)
	}

	if !strings.Contains(formatted.Context, "The $state rune") {
		test.Errorf("expected content in context, got: %s", formatted.Context)
	}
}

func TestFormatContext_EmptyResults(test *testing.T) {
	results := []SearchResult{}

	config := DefaultFormatConfig()
	formatted := FormatContext(results, "query", "source", config)

	if formatted.ResultCount != 0 {
		test.Errorf("expected 0 results, got %d", formatted.ResultCount)
	}

	if !strings.Contains(formatted.Context, "No relevant documentation found") {
		test.Errorf("expected 'no results' message, got: %s", formatted.Context)
	}
}

func TestFormatContext_Truncation(test *testing.T) {
	// Create long content that exceeds MaxTokens
	long_content := strings.Repeat("This is some long documentation content. ", 200)

	results := []SearchResult{
		{
			ChunkID:     "chunk1",
			Content:     long_content,
			FilePath:    "docs/file1.md",
			HeadingPath: []string{"Title1"},
		},
		{
			ChunkID:     "chunk2",
			Content:     long_content,
			FilePath:    "docs/file2.md",
			HeadingPath: []string{"Title2"},
		},
	}

	config := FormatConfig{
		MaxTokens:       100, // Very small limit
		IncludeCitation: true,
		IncludeScores:   false,
	}

	formatted := FormatContext(results, "query", "source", config)

	// Should be truncated - can't fit both results
	if !formatted.Truncated {
		test.Error("expected truncation with small MaxTokens")
	}

	if formatted.ResultCount >= len(results) {
		test.Errorf("expected fewer results due to truncation, got %d of %d", formatted.ResultCount, len(results))
	}
}

func TestFormatContext_WithScores(test *testing.T) {
	results := []SearchResult{
		{
			ChunkID:     "chunk1",
			Score:       0.875,
			Content:     "Content",
			FilePath:    "docs/file.md",
			HeadingPath: []string{"Title"},
		},
	}

	config := FormatConfig{
		MaxTokens:       2000,
		IncludeCitation: false,
		IncludeScores:   true,
	}

	formatted := FormatContext(results, "query", "source", config)

	if !strings.Contains(formatted.Context, "Score: 0.875") {
		test.Errorf("expected score in context when IncludeScores=true, got: %s", formatted.Context)
	}
}

func TestFormatContext_NoCitation(test *testing.T) {
	results := []SearchResult{
		{
			ChunkID:     "chunk1",
			Content:     "Content",
			FilePath:    "docs/file.md",
			HeadingPath: []string{"Title"},
		},
	}

	config := FormatConfig{
		MaxTokens:       2000,
		IncludeCitation: false,
		IncludeScores:   false,
	}

	formatted := FormatContext(results, "query", "source", config)

	if strings.Contains(formatted.Context, "Source:") {
		test.Errorf("should not include citation when IncludeCitation=false, got: %s", formatted.Context)
	}
}

func TestFormatForCLI_Basic(test *testing.T) {
	results := []SearchResult{
		{
			ChunkID:     "chunk1",
			Score:       0.85,
			FilePath:    "docs/svelte/reactivity.md",
			HeadingPath: []string{"Svelte", "Reactivity"},
			Content:     "Content here",
		},
		{
			ChunkID:     "chunk2",
			Score:       0.72,
			FilePath:    "docs/svelte/components.md",
			HeadingPath: []string{"Components"},
			Content:     "More content",
		},
	}

	output := FormatForCLI(results, false)

	if !strings.Contains(output, "[1] Svelte > Reactivity") {
		test.Errorf("expected result 1 heading, got: %s", output)
	}

	if !strings.Contains(output, "[2] Components") {
		test.Errorf("expected result 2 heading, got: %s", output)
	}

	if !strings.Contains(output, "Score: 0.850") {
		test.Errorf("expected score in output, got: %s", output)
	}
}

func TestFormatForCLI_WithContent(test *testing.T) {
	results := []SearchResult{
		{
			ChunkID:     "chunk1",
			Score:       0.85,
			FilePath:    "docs/file.md",
			HeadingPath: []string{"Title"},
			Content:     "This is the content preview that should appear.",
		},
	}

	output := FormatForCLI(results, true)

	if !strings.Contains(output, "This is the content preview") {
		test.Errorf("expected content preview when show_content=true, got: %s", output)
	}
}

func TestFormatForCLI_ContentTruncation(test *testing.T) {
	long_content := strings.Repeat("word ", 100)

	results := []SearchResult{
		{
			ChunkID:     "chunk1",
			Score:       0.85,
			FilePath:    "docs/file.md",
			HeadingPath: []string{"Title"},
			Content:     long_content,
		},
	}

	output := FormatForCLI(results, true)

	// Content should be truncated to ~200 chars
	if !strings.Contains(output, "...") {
		test.Errorf("expected truncation indicator, got: %s", output)
	}
}

func TestFormatForCLI_EmptyResults(test *testing.T) {
	results := []SearchResult{}
	output := FormatForCLI(results, false)

	if !strings.Contains(output, "No results found") {
		test.Errorf("expected 'no results' message, got: %s", output)
	}
}

func TestFormatAsJSON(test *testing.T) {
	results := []SearchResult{
		{
			ChunkID:     "chunk1",
			Score:       0.85,
			FilePath:    "docs/file.md",
			HeadingPath: []string{"Title"},
			Content:     "Content",
		},
	}

	json_output, error := FormatAsJSON(results, "test query", "svelte")
	if error != nil {
		test.Fatalf("FormatAsJSON failed: %v", error)
	}

	// Verify it's valid JSON
	var parsed map[string]interface{}
	if error := json.Unmarshal([]byte(json_output), &parsed); error != nil {
		test.Fatalf("invalid JSON output: %v", error)
	}

	if parsed["query"] != "test query" {
		test.Errorf("expected query='test query', got %v", parsed["query"])
	}

	if parsed["source"] != "svelte" {
		test.Errorf("expected source='svelte', got %v", parsed["source"])
	}

	if parsed["count"].(float64) != 1 {
		test.Errorf("expected count=1, got %v", parsed["count"])
	}
}

func Test_format_heading_path(test *testing.T) {
	cases := []struct {
		input    []string
		expected string
	}{
		{[]string{"A", "B", "C"}, "A > B > C"},
		{[]string{"Single"}, "Single"},
		{[]string{}, ""},
		{nil, ""},
	}

	for _, tc := range cases {
		result := format_heading_path(tc.input)
		if result != tc.expected {
			test.Errorf("format_heading_path(%v) = %q, expected %q", tc.input, result, tc.expected)
		}
	}
}

func Test_extract_title_from_path(test *testing.T) {
	cases := []struct {
		input       string
		expected    string
		expect_error bool
	}{
		{"docs/svelte/getting-started.md", "Getting Started", false},
		{"docs/reactivity.md", "Reactivity", false},
		{"file.md", "File", false},
		{"multi-word-title.md", "Multi Word Title", false},
		{"", "", true},
	}

	for _, tc := range cases {
		result, error := extract_title_from_path(tc.input)
		if tc.expect_error {
			if error == nil {
				test.Errorf("extract_title_from_path(%q) expected error, got nil", tc.input)
			}
		} else {
			if error != nil {
				test.Errorf("extract_title_from_path(%q) unexpected error: %v", tc.input, error)
			}
			if result != tc.expected {
				test.Errorf("extract_title_from_path(%q) = %q, expected %q", tc.input, result, tc.expected)
			}
		}
	}
}

func Test_format_citation(test *testing.T) {
	cases := []struct {
		file_path string
		anchor    string
		expected  string
	}{
		{"docs/file.md", "section", "docs/file.md#section"},
		{"docs/file.md", "", "docs/file.md"},
		{"path/to/doc.md", "anchor", "path/to/doc.md#anchor"},
	}

	for _, tc := range cases {
		result := format_citation(tc.file_path, tc.anchor)
		if result != tc.expected {
			test.Errorf("format_citation(%q, %q) = %q, expected %q", tc.file_path, tc.anchor, result, tc.expected)
		}
	}
}
