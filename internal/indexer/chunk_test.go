package indexer

import (
	"strings"
	"testing"
)

func TestGenerateChunks_SimpleDocument(test *testing.T) {
	doc := &Document{
		FilePath: "test.md",
		Blocks: []Block{
			HeadingBlock{Level: 1, Text: "Title", Anchor: "title", Path: []string{"Title"}},
			ParagraphBlock{Content: "Introduction text."},
		},
	}

	chunks := GenerateChunks(doc, "svelte", "5.48.5")

	if len(chunks) != 1 {
		test.Fatalf("Expected 1 chunk, got %d", len(chunks))
	}

	chunk := chunks[0]
	if chunk.TargetID != "svelte" {
		test.Errorf("Expected target 'svelte', got %q", chunk.TargetID)
	}
	if chunk.Version != "5.48.5" {
		test.Errorf("Expected version '5.48.5', got %q", chunk.Version)
	}
	if chunk.FilePath != "test.md" {
		test.Errorf("Expected file path 'test.md', got %q", chunk.FilePath)
	}
}

func TestGenerateChunks_SplitsByH2(test *testing.T) {
	// Use content large enough to avoid tiny-chunk merging (MIN_CHUNK_CHARS = 200)
	long_content := strings.Repeat("This is content for the section. ", 10)

	doc := &Document{
		FilePath: "test.md",
		Blocks: []Block{
			HeadingBlock{Level: 2, Text: "Section 1", Anchor: "section-1", Path: []string{"Section 1"}},
			ParagraphBlock{Content: long_content},
			HeadingBlock{Level: 2, Text: "Section 2", Anchor: "section-2", Path: []string{"Section 2"}},
			ParagraphBlock{Content: long_content},
		},
	}

	chunks := GenerateChunks(doc, "svelte", "5.48.5")

	if len(chunks) != 2 {
		test.Fatalf("Expected 2 chunks (split by H2), got %d", len(chunks))
	}

	if chunks[0].Anchor != "section-1" {
		test.Errorf("First chunk anchor should be 'section-1', got %q", chunks[0].Anchor)
	}
	if chunks[1].Anchor != "section-2" {
		test.Errorf("Second chunk anchor should be 'section-2', got %q", chunks[1].Anchor)
	}
}

func TestGenerateChunks_H3StaysInSection(test *testing.T) {
	doc := &Document{
		FilePath: "test.md",
		Blocks: []Block{
			HeadingBlock{Level: 2, Text: "Main", Anchor: "main", Path: []string{"Main"}},
			ParagraphBlock{Content: "Intro."},
			HeadingBlock{Level: 3, Text: "Sub", Anchor: "sub", Path: []string{"Main", "Sub"}},
			ParagraphBlock{Content: "Sub content."},
		},
	}

	chunks := GenerateChunks(doc, "svelte", "5.48.5")

	// H3 should not split if section is small enough
	if len(chunks) != 1 {
		test.Fatalf("Expected 1 chunk (H3 stays with H2), got %d", len(chunks))
	}

	// Content should include both heading and sub-heading content
	if !strings.Contains(chunks[0].Content, "Intro") {
		test.Error("Chunk should contain intro text")
	}
	if !strings.Contains(chunks[0].Content, "Sub content") {
		test.Error("Chunk should contain sub content")
	}
}

func TestGenerateChunks_CodeBlockIntact(test *testing.T) {
	doc := &Document{
		FilePath: "test.md",
		Blocks: []Block{
			HeadingBlock{Level: 2, Text: "Code", Anchor: "code", Path: []string{"Code"}},
			CodeBlock{Language: "go", Content: "func main() {\n    println(\"hello\")\n}"},
			ParagraphBlock{Content: "Explanation."},
		},
	}

	chunks := GenerateChunks(doc, "svelte", "5.48.5")

	// Code should remain intact
	found_code := false
	for _, chunk := range chunks {
		if strings.Contains(chunk.Content, "func main()") {
			found_code = true
			if chunk.HasCode != true {
				test.Error("Chunk with code should have HasCode=true")
			}
			// Verify code block is not split
			if !strings.Contains(chunk.Content, "println") {
				test.Error("Code block was split!")
			}
		}
	}

	if !found_code {
		test.Error("Code block not found in any chunk")
	}
}

func TestGenerateChunks_HasCodeFlag(test *testing.T) {
	// Use content large enough to avoid tiny-chunk merging
	long_content := strings.Repeat("This is content for the section. ", 10)
	long_code := strings.Repeat("console.log('hello world');\n", 10)

	doc := &Document{
		FilePath: "test.md",
		Blocks: []Block{
			HeadingBlock{Level: 2, Text: "No Code", Anchor: "no-code", Path: []string{"No Code"}},
			ParagraphBlock{Content: long_content},
			HeadingBlock{Level: 2, Text: "With Code", Anchor: "with-code", Path: []string{"With Code"}},
			CodeBlock{Language: "js", Content: long_code},
		},
	}

	chunks := GenerateChunks(doc, "svelte", "5.48.5")

	if len(chunks) != 2 {
		test.Fatalf("Expected 2 chunks, got %d", len(chunks))
	}

	if chunks[0].HasCode != false {
		test.Error("First chunk should have HasCode=false")
	}
	if chunks[1].HasCode != true {
		test.Error("Second chunk should have HasCode=true")
	}
}

func TestGenerateChunks_ChunkIDStability(test *testing.T) {
	doc := &Document{
		FilePath: "test.md",
		Blocks: []Block{
			HeadingBlock{Level: 2, Text: "Stable", Anchor: "stable", Path: []string{"Stable"}},
			ParagraphBlock{Content: "Same content."},
		},
	}

	chunks1 := GenerateChunks(doc, "svelte", "5.48.5")
	chunks2 := GenerateChunks(doc, "svelte", "5.48.5")

	if chunks1[0].ID != chunks2[0].ID {
		test.Error("Same input should produce same chunk ID")
	}
	if chunks1[0].ContentHash != chunks2[0].ContentHash {
		test.Error("Same content should produce same content hash")
	}
}

func TestGenerateChunks_ChunkIDChangesWithContent(test *testing.T) {
	doc1 := &Document{
		FilePath: "test.md",
		Blocks: []Block{
			HeadingBlock{Level: 2, Text: "Test", Anchor: "test", Path: []string{"Test"}},
			ParagraphBlock{Content: "Content A"},
		},
	}
	doc2 := &Document{
		FilePath: "test.md",
		Blocks: []Block{
			HeadingBlock{Level: 2, Text: "Test", Anchor: "test", Path: []string{"Test"}},
			ParagraphBlock{Content: "Content B"},
		},
	}

	chunks1 := GenerateChunks(doc1, "svelte", "5.48.5")
	chunks2 := GenerateChunks(doc2, "svelte", "5.48.5")

	if chunks1[0].ID == chunks2[0].ID {
		test.Error("Different content should produce different chunk ID")
	}
}

func TestGenerateChunks_TokenCount(test *testing.T) {
	doc := &Document{
		FilePath: "test.md",
		Blocks: []Block{
			HeadingBlock{Level: 2, Text: "Test", Anchor: "test", Path: []string{"Test"}},
			ParagraphBlock{Content: strings.Repeat("word ", 100)}, // ~500 chars
		},
	}

	chunks := GenerateChunks(doc, "svelte", "5.48.5")

	if chunks[0].TokenCount == 0 {
		test.Error("TokenCount should not be 0")
	}

	// ~500 chars / 4 ≈ 125 tokens
	if chunks[0].TokenCount < 100 || chunks[0].TokenCount > 200 {
		test.Errorf("TokenCount seems wrong: %d", chunks[0].TokenCount)
	}
}

func TestGenerateChunks_HeadingPath(test *testing.T) {
	// HeadingPath comes from the HeadingBlock.Path property set during parsing
	long_content := strings.Repeat("This is content for the section. ", 10)

	doc := &Document{
		FilePath: "test.md",
		Blocks: []Block{
			HeadingBlock{Level: 2, Text: "Basics", Anchor: "basics", Path: []string{"Guide", "Basics"}},
			ParagraphBlock{Content: long_content},
		},
	}

	chunks := GenerateChunks(doc, "svelte", "5.48.5")

	if len(chunks) != 1 {
		test.Fatalf("Expected 1 chunk, got %d", len(chunks))
	}

	if len(chunks[0].HeadingPath) != 2 {
		test.Fatalf("Expected heading path length 2, got %d", len(chunks[0].HeadingPath))
	}
	if chunks[0].HeadingPath[0] != "Guide" || chunks[0].HeadingPath[1] != "Basics" {
		test.Errorf("Unexpected heading path: %v", chunks[0].HeadingPath)
	}
}

func TestGenerateChunks_EmptyDocument(test *testing.T) {
	doc := &Document{
		FilePath: "empty.md",
		Blocks:   []Block{},
	}

	chunks := GenerateChunks(doc, "svelte", "5.48.5")

	if len(chunks) != 0 {
		test.Errorf("Expected 0 chunks for empty doc, got %d", len(chunks))
	}
}

func TestGenerateChunks_ContentBeforeFirstHeading(test *testing.T) {
	doc := &Document{
		FilePath: "test.md",
		Blocks: []Block{
			ParagraphBlock{Content: "Preamble before any heading."},
			HeadingBlock{Level: 2, Text: "First", Anchor: "first", Path: []string{"First"}},
			ParagraphBlock{Content: "First section content."},
		},
	}

	chunks := GenerateChunks(doc, "svelte", "5.48.5")

	// Should have 2 chunks: preamble and first section
	if len(chunks) < 1 {
		test.Fatal("Expected at least 1 chunk")
	}

	// First chunk should contain preamble
	has_preamble := false
	for _, chunk := range chunks {
		if strings.Contains(chunk.Content, "Preamble") {
			has_preamble = true
			break
		}
	}
	if !has_preamble {
		test.Error("Preamble content should be in a chunk")
	}
}

func TestEstimateTokens(test *testing.T) {
	tests := []struct {
		content  string
		expected int
	}{
		{"", 0},
		{"test", 1},
		{"hello world", 2}, // 11 chars / 4 = 2
		{strings.Repeat("a", 400), 100},
	}

	for _, tc := range tests {
		result := estimate_tokens(tc.content)
		if result != tc.expected {
			test.Errorf("estimate_tokens(%q) = %d, expected %d", tc.content[:min(10, len(tc.content))], result, tc.expected)
		}
	}
}

func TestGenerateChunkID(test *testing.T) {
	id := generate_chunk_id("svelte", "5.48.5", "test.md", "intro", "abc123")

	// Should be 16 hex characters
	if len(id) != 16 {
		test.Errorf("Expected ID length 16, got %d", len(id))
	}

	// Should be deterministic
	id2 := generate_chunk_id("svelte", "5.48.5", "test.md", "intro", "abc123")
	if id != id2 {
		test.Error("Same input should produce same ID")
	}

	// Should change with different input
	id3 := generate_chunk_id("svelte", "5.48.5", "test.md", "intro", "xyz789")
	if id == id3 {
		test.Error("Different input should produce different ID")
	}
}

func TestMergeTinyChunks(test *testing.T) {
	// Create chunks where first is tiny
	tiny := Chunk{
		ID:          "1",
		TargetID:    "svelte",
		Version:     "5.48.5",
		FilePath:    "test.md",
		HeadingPath: []string{"Test"},
		Anchor:      "test",
		Content:     "Small",
		ContentHash: "hash1",
		TokenCount:  1, // Very small
	}

	normal := Chunk{
		ID:          "2",
		TargetID:    "svelte",
		Version:     "5.48.5",
		FilePath:    "test.md",
		HeadingPath: []string{"Test"},
		Anchor:      "test",
		Content:     "Normal sized content here.",
		ContentHash: "hash2",
		TokenCount:  50,
	}

	chunks := []Chunk{tiny, normal}
	result := merge_tiny_chunks(chunks)

	// Should merge into 1 chunk
	if len(result) != 1 {
		test.Errorf("Expected 1 merged chunk, got %d", len(result))
	}

	if !strings.Contains(result[0].Content, "Small") {
		test.Error("Merged chunk should contain small chunk content")
	}
	if !strings.Contains(result[0].Content, "Normal") {
		test.Error("Merged chunk should contain normal chunk content")
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
