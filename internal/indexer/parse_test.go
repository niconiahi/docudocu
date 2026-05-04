package indexer

import (
	"testing"
)

func TestParse_SimpleHeading(test *testing.T) {
	content := `# Main Title

Some content here.`

	doc, error := Parse("test.md", content)
	if error != nil {
		test.Fatalf("Parse failed: %v", error)
	}

	if len(doc.Blocks) != 2 {
		test.Fatalf("Expected 2 blocks, got %d", len(doc.Blocks))
	}

	heading, ok := doc.Blocks[0].(HeadingBlock)
	if !ok {
		test.Fatal("First block should be heading")
	}

	if heading.Level != 1 {
		test.Errorf("Expected level 1, got %d", heading.Level)
	}
	if heading.Text != "Main Title" {
		test.Errorf("Expected 'Main Title', got %q", heading.Text)
	}
	if heading.Anchor != "main-title" {
		test.Errorf("Expected anchor 'main-title', got %q", heading.Anchor)
	}
}

func TestParse_HeadingLevels(test *testing.T) {
	content := `# H1
## H2
### H3
#### H4
##### H5
###### H6`

	doc, error := Parse("test.md", content)
	if error != nil {
		test.Fatalf("Parse failed: %v", error)
	}

	expected_levels := []int{1, 2, 3, 4, 5, 6}
	for i, block := range doc.Blocks {
		heading, ok := block.(HeadingBlock)
		if !ok {
			test.Errorf("Block %d should be heading", i)
			continue
		}
		if heading.Level != expected_levels[i] {
			test.Errorf("Block %d: expected level %d, got %d", i, expected_levels[i], heading.Level)
		}
	}
}

func TestParse_HeadingPath(test *testing.T) {
	content := `# Introduction
## Getting Started
### Installation
## Advanced
### Configuration`

	doc, error := Parse("test.md", content)
	if error != nil {
		test.Fatalf("Parse failed: %v", error)
	}

	tests := []struct {
		index    int
		expected []string
	}{
		{0, []string{"Introduction"}},
		{1, []string{"Introduction", "Getting Started"}},
		{2, []string{"Introduction", "Getting Started", "Installation"}},
		{3, []string{"Introduction", "Advanced"}},
		{4, []string{"Introduction", "Advanced", "Configuration"}},
	}

	for _, tc := range tests {
		heading, ok := doc.Blocks[tc.index].(HeadingBlock)
		if !ok {
			test.Errorf("Block %d should be heading", tc.index)
			continue
		}

		if len(heading.Path) != len(tc.expected) {
			test.Errorf("Block %d: expected path length %d, got %d", tc.index, len(tc.expected), len(heading.Path))
			continue
		}

		for i, p := range tc.expected {
			if heading.Path[i] != p {
				test.Errorf("Block %d, path[%d]: expected %q, got %q", tc.index, i, p, heading.Path[i])
			}
		}
	}
}

func TestParse_CodeBlock(test *testing.T) {
	content := "# Example\n\n```go\nfunc main() {\n    println(\"hello\")\n}\n```\n\nMore text."

	doc, error := Parse("test.md", content)
	if error != nil {
		test.Fatalf("Parse failed: %v", error)
	}

	if len(doc.Blocks) != 3 {
		test.Fatalf("Expected 3 blocks, got %d", len(doc.Blocks))
	}

	code, ok := doc.Blocks[1].(CodeBlock)
	if !ok {
		test.Fatal("Second block should be code")
	}

	if code.Language != "go" {
		test.Errorf("Expected language 'go', got %q", code.Language)
	}

	expected_content := "func main() {\n    println(\"hello\")\n}"
	if code.Content != expected_content {
		test.Errorf("Expected content %q, got %q", expected_content, code.Content)
	}
}

func TestParse_CodeBlockNoLanguage(test *testing.T) {
	content := "```\nplain text\n```"

	doc, error := Parse("test.md", content)
	if error != nil {
		test.Fatalf("Parse failed: %v", error)
	}

	code, ok := doc.Blocks[0].(CodeBlock)
	if !ok {
		test.Fatal("First block should be code")
	}

	if code.Language != "" {
		test.Errorf("Expected empty language, got %q", code.Language)
	}
}

func TestParse_Paragraph(test *testing.T) {
	content := `# Title

This is a paragraph
that spans multiple lines.

Another paragraph here.`

	doc, error := Parse("test.md", content)
	if error != nil {
		test.Fatalf("Parse failed: %v", error)
	}

	if len(doc.Blocks) != 3 {
		test.Fatalf("Expected 3 blocks, got %d", len(doc.Blocks))
	}

	para1, ok := doc.Blocks[1].(ParagraphBlock)
	if !ok {
		test.Fatal("Second block should be paragraph")
	}

	expected := "This is a paragraph\nthat spans multiple lines."
	if para1.Content != expected {
		test.Errorf("Expected %q, got %q", expected, para1.Content)
	}
}

func TestParse_ExplicitAnchor(test *testing.T) {
	content := `## Custom Anchor {#my-custom-id}`

	doc, error := Parse("test.md", content)
	if error != nil {
		test.Fatalf("Parse failed: %v", error)
	}

	heading, ok := doc.Blocks[0].(HeadingBlock)
	if !ok {
		test.Fatal("First block should be heading")
	}

	if heading.Anchor != "my-custom-id" {
		test.Errorf("Expected anchor 'my-custom-id', got %q", heading.Anchor)
	}

	if heading.Text != "Custom Anchor" {
		test.Errorf("Expected text 'Custom Anchor', got %q", heading.Text)
	}
}

func TestParse_DuplicateAnchors(test *testing.T) {
	content := `## Example
## Example
## Example`

	doc, error := Parse("test.md", content)
	if error != nil {
		test.Fatalf("Parse failed: %v", error)
	}

	expected_anchors := []string{"example", "example-1", "example-2"}
	for i, block := range doc.Blocks {
		heading, ok := block.(HeadingBlock)
		if !ok {
			test.Errorf("Block %d should be heading", i)
			continue
		}
		if heading.Anchor != expected_anchors[i] {
			test.Errorf("Block %d: expected anchor %q, got %q", i, expected_anchors[i], heading.Anchor)
		}
	}
}

func TestParse_FilePath(test *testing.T) {
	content := "# Test"
	file_path := "01-introduction/02-overview.md"

	doc, error := Parse(file_path, content)
	if error != nil {
		test.Fatalf("Parse failed: %v", error)
	}

	if doc.FilePath != file_path {
		test.Errorf("Expected file path %q, got %q", file_path, doc.FilePath)
	}
}

func TestParse_SvelteStateExample(test *testing.T) {
	content := `## $state

Reactive state is declared with the $state rune:

` + "```svelte" + `
<script>
    let count = $state(0);
</script>

<button onclick={() => count++}>
    clicks: {count}
</button>
` + "```" + `

The compiler transforms this at build time.`

	doc, error := Parse("03-runes/01-state.md", content)
	if error != nil {
		test.Fatalf("Parse failed: %v", error)
	}

	if len(doc.Blocks) != 4 {
		test.Fatalf("Expected 4 blocks, got %d", len(doc.Blocks))
	}

	// Check heading
	heading, ok := doc.Blocks[0].(HeadingBlock)
	if !ok {
		test.Fatal("First block should be heading")
	}
	if heading.Text != "$state" {
		test.Errorf("Expected text '$state', got %q", heading.Text)
	}
	if heading.Anchor != "state" {
		test.Errorf("Expected anchor 'state', got %q", heading.Anchor)
	}

	// Check code block
	code, ok := doc.Blocks[2].(CodeBlock)
	if !ok {
		test.Fatal("Third block should be code")
	}
	if code.Language != "svelte" {
		test.Errorf("Expected language 'svelte', got %q", code.Language)
	}
}

func TestGenerateAnchor_Simple(test *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Hello World", "hello-world"},
		{"What is $state?", "what-is-state"},
		{"$derived", "derived"},
		{"on:click", "onclick"},
		{"bind:value", "bindvalue"},
		{"+page.svelte", "pagesvelte"},
		{"Multiple   Spaces", "multiple-spaces"},
		{"Under_score", "under-score"},
		{"123 Numbers", "123-numbers"},
		{"", ""},
	}

	for _, tc := range tests {
		result := GenerateAnchor(tc.input)
		if result != tc.expected {
			test.Errorf("GenerateAnchor(%q) = %q, expected %q", tc.input, result, tc.expected)
		}
	}
}

func TestParse_EmptyDocument(test *testing.T) {
	doc, error := Parse("empty.md", "")
	if error != nil {
		test.Fatalf("Parse failed: %v", error)
	}

	if len(doc.Blocks) != 0 {
		test.Errorf("Expected 0 blocks, got %d", len(doc.Blocks))
	}
}

func TestParse_OnlyCodeBlock(test *testing.T) {
	content := "```js\nconsole.log('hello');\n```"

	doc, error := Parse("code.md", content)
	if error != nil {
		test.Fatalf("Parse failed: %v", error)
	}

	if len(doc.Blocks) != 1 {
		test.Fatalf("Expected 1 block, got %d", len(doc.Blocks))
	}

	code, ok := doc.Blocks[0].(CodeBlock)
	if !ok {
		test.Fatal("Block should be code")
	}
	if code.Content != "console.log('hello');" {
		test.Errorf("Unexpected content: %q", code.Content)
	}
}

func TestParse_UnclosedCodeBlock(test *testing.T) {
	content := "```go\nfunc broken() {\n// no closing fence"

	doc, error := Parse("broken.md", content)
	if error != nil {
		test.Fatalf("Parse failed: %v", error)
	}

	if len(doc.Blocks) != 1 {
		test.Fatalf("Expected 1 block, got %d", len(doc.Blocks))
	}

	code, ok := doc.Blocks[0].(CodeBlock)
	if !ok {
		test.Fatal("Block should be code")
	}

	// Should contain remaining lines
	if code.Content == "" {
		test.Error("Code block should have content despite missing fence")
	}
}

func TestParse_NestedCodeFences(test *testing.T) {
	// Using 4 backticks to wrap 3 backticks
	content := "````markdown\nExample:\n```go\ncode\n```\n````"

	doc, error := Parse("nested.md", content)
	if error != nil {
		test.Fatalf("Parse failed: %v", error)
	}

	if len(doc.Blocks) != 1 {
		test.Fatalf("Expected 1 block, got %d", len(doc.Blocks))
	}

	code, ok := doc.Blocks[0].(CodeBlock)
	if !ok {
		test.Fatal("Block should be code")
	}

	// Inner fences should be preserved
	if code.Language != "markdown" {
		test.Errorf("Expected language 'markdown', got %q", code.Language)
	}
}

func TestParse_HeadingWithCode(test *testing.T) {
	content := "## Using `$state` in components"

	doc, error := Parse("test.md", content)
	if error != nil {
		test.Fatalf("Parse failed: %v", error)
	}

	heading, ok := doc.Blocks[0].(HeadingBlock)
	if !ok {
		test.Fatal("Block should be heading")
	}

	if heading.Text != "Using `$state` in components" {
		test.Errorf("Heading text should preserve backticks: %q", heading.Text)
	}
}
