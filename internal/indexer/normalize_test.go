package indexer

import (
	"strings"
	"testing"
)

func TestNormalize_CRLF(test *testing.T) {
	input := []byte("line1\r\nline2\r\nline3\r\n")
	result := Normalize(input)

	if strings.Contains(result.Content, "\r") {
		test.Error("CRLF not converted to LF")
	}

	expected_lines := 3
	actual_lines := strings.Count(result.Content, "\n")
	if actual_lines != expected_lines {
		test.Errorf("Expected %d newlines, got %d", expected_lines, actual_lines)
	}
}

func TestNormalize_TrailingWhitespace(test *testing.T) {
	input := []byte("line1   \nline2\t\t\nline3 \t \n")
	result := Normalize(input)

	lines := strings.Split(result.Content, "\n")
	for i, line := range lines {
		if i == len(lines)-1 && line == "" {
			continue // Last line after final newline
		}
		if strings.HasSuffix(line, " ") || strings.HasSuffix(line, "\t") {
			test.Errorf("Line %d has trailing whitespace: %q", i+1, line)
		}
	}
}

func TestNormalize_BlankLineCollapse(test *testing.T) {
	input := []byte("line1\n\n\n\n\nline2\n\n\nline3")
	result := Normalize(input)

	// Count consecutive blank lines
	lines := strings.Split(result.Content, "\n")
	blank_count := 0
	max_blank := 0

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			blank_count++
			if blank_count > max_blank {
				max_blank = blank_count
			}
		} else {
			blank_count = 0
		}
	}

	if max_blank > 2 {
		test.Errorf("Found %d consecutive blank lines, max should be 2", max_blank)
	}
}

func TestNormalize_PreservesCodeBlockWhitespace(test *testing.T) {
	input := []byte(`Some text

` + "```go" + `
func example() {
    indented := "value"
    tabs	here
}
` + "```" + `

More text`)

	result := Normalize(input)

	// Code block content should preserve internal whitespace
	if !strings.Contains(result.Content, "    indented") {
		test.Error("Code block indentation not preserved")
	}
	if !strings.Contains(result.Content, "tabs\there") {
		test.Error("Code block tabs not preserved")
	}
}

func TestNormalize_PreservesCodeBlockBlankLines(test *testing.T) {
	input := []byte(`Text before

` + "```" + `
line1



line2
` + "```" + `

Text after`)

	result := Normalize(input)

	// Inside code block, blank lines should NOT be collapsed
	code_start := strings.Index(result.Content, "```\n")
	code_end := strings.LastIndex(result.Content, "\n```")
	code_content := result.Content[code_start+4 : code_end]

	blank_count := 0
	for _, line := range strings.Split(code_content, "\n") {
		if strings.TrimSpace(line) == "" {
			blank_count++
		}
	}

	if blank_count < 3 {
		test.Errorf("Code block blank lines were collapsed: found %d, expected 3+", blank_count)
	}
}

func TestNormalize_TrimsDocument(test *testing.T) {
	input := []byte("\n\n\n  Content here  \n\n\n")
	result := Normalize(input)

	if strings.HasPrefix(result.Content, "\n") {
		test.Error("Leading newlines not trimmed")
	}
	if strings.HasPrefix(result.Content, " ") {
		test.Error("Leading spaces not trimmed")
	}
	// Should end with exactly one newline
	if !strings.HasSuffix(result.Content, "here\n") {
		test.Errorf("Unexpected ending: %q", result.Content[len(result.Content)-10:])
	}
}

func TestNormalize_HashDeterminism(test *testing.T) {
	input := []byte("Hello World\n")

	result1 := Normalize(input)
	result2 := Normalize(input)

	if result1.ContentHash != result2.ContentHash {
		test.Error("Same input produced different hashes")
	}
}

func TestNormalize_HashChangesWithContent(test *testing.T) {
	input1 := []byte("Hello World")
	input2 := []byte("Hello World!")

	result1 := Normalize(input1)
	result2 := Normalize(input2)

	if result1.ContentHash == result2.ContentHash {
		test.Error("Different content produced same hash")
	}
}

func TestNormalize_HashLength(test *testing.T) {
	input := []byte("test content")
	result := Normalize(input)

	// SHA256 produces 64 hex characters
	if len(result.ContentHash) != 64 {
		test.Errorf("Expected hash length 64, got %d", len(result.ContentHash))
	}
}

func TestNormalize_NestedCodeFences(test *testing.T) {
	// Markdown example showing code fence syntax
	input := []byte(`How to write code blocks:

` + "````markdown" + `
Here's an example:

` + "```go" + `
func hello() {}
` + "```" + `
` + "````" + `

End of document`)

	result := Normalize(input)

	// Should not error and should contain the nested fence
	if !strings.Contains(result.Content, "```go") {
		test.Error("Nested code fence not preserved")
	}
}

func TestNormalize_SvelteDocExample(test *testing.T) {
	// Real-world example from Svelte docs
	input := []byte(`## $state

Reactive state is declared with the $state rune:

` + "```svelte" + `
<script>
    let count = $state(0);
</script>

<button onclick={() => count++}>
    clicks: {count}
</button>
` + "```" + `

The $state rune creates reactive state.`)

	result := Normalize(input)

	// Verify structure preserved
	if !strings.Contains(result.Content, "## $state") {
		test.Error("Heading not preserved")
	}
	if !strings.Contains(result.Content, "$state(0)") {
		test.Error("Code content not preserved")
	}
	if !strings.Contains(result.Content, "```svelte") {
		test.Error("Language tag not preserved")
	}
}

func TestNormalize_MixedLineEndings(test *testing.T) {
	// File with mixed line endings (happens with git sometimes)
	input := []byte("line1\r\nline2\nline3\r\nline4\n")
	result := Normalize(input)

	if strings.Contains(result.Content, "\r") {
		test.Error("Mixed line endings not normalized")
	}

	lines := strings.Split(strings.TrimSuffix(result.Content, "\n"), "\n")
	if len(lines) != 4 {
		test.Errorf("Expected 4 lines, got %d", len(lines))
	}
}

func TestNormalize_EmptyInput(test *testing.T) {
	input := []byte("")
	result := Normalize(input)

	// Should produce a single newline
	if result.Content != "\n" {
		test.Errorf("Empty input should produce single newline, got %q", result.Content)
	}

	// Hash should still be valid
	if len(result.ContentHash) != 64 {
		test.Error("Invalid hash for empty input")
	}
}

func TestNormalize_OnlyWhitespace(test *testing.T) {
	input := []byte("   \n\t\t\n   \n")
	result := Normalize(input)

	// Should produce a single newline after trimming
	if result.Content != "\n" {
		test.Errorf("Whitespace-only input should produce single newline, got %q", result.Content)
	}
}

func TestNormalize_StripsFrontmatter(test *testing.T) {
	input := []byte(`---
title: Advanced
description: Advanced topics
---

# Advanced Topics

This is the actual content.`)

	result := Normalize(input)

	// Frontmatter should be removed
	if strings.Contains(result.Content, "---") {
		test.Error("Frontmatter delimiter still present")
	}
	if strings.Contains(result.Content, "title:") {
		test.Error("Frontmatter content still present")
	}

	// Actual content should be preserved
	if !strings.Contains(result.Content, "# Advanced Topics") {
		test.Error("Heading not preserved")
	}
	if !strings.Contains(result.Content, "This is the actual content") {
		test.Error("Body content not preserved")
	}
}

func TestNormalize_FrontmatterOnlyFile(test *testing.T) {
	// Some index files may contain only frontmatter
	input := []byte(`---
title: Index
---
`)

	result := Normalize(input)

	// After stripping frontmatter, should be mostly empty (just newline)
	trimmed := strings.TrimSpace(result.Content)
	if trimmed != "" {
		test.Errorf("Frontmatter-only file should be empty after stripping, got %q", trimmed)
	}
}

func TestNormalize_FrontmatterWithDashesInContent(test *testing.T) {
	// Make sure we don't strip content that looks like frontmatter
	input := []byte(`---
title: Example
---

# Section

Here is a horizontal rule:

---

More content after the rule.`)

	result := Normalize(input)

	// The horizontal rule (---) in the content should be preserved
	// Frontmatter at the start should be removed
	if !strings.Contains(result.Content, "horizontal rule") {
		test.Error("Content before horizontal rule not preserved")
	}
	if !strings.Contains(result.Content, "More content") {
		test.Error("Content after horizontal rule not preserved")
	}
}

func TestNormalize_NoFrontmatter(test *testing.T) {
	// File without frontmatter should be unchanged (except normalization)
	input := []byte(`# Title

Some content here.

## Section

More content.`)

	result := Normalize(input)

	if !strings.Contains(result.Content, "# Title") {
		test.Error("Title not preserved")
	}
	if !strings.Contains(result.Content, "## Section") {
		test.Error("Section heading not preserved")
	}
}
