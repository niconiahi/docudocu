package search

import (
	"testing"
)

func TestExtractSectionFromContent(test *testing.T) {
	content := `# Main Title

Some intro text.

## First Section

Content of first section.

More content here.

### Subsection

Nested content.

## Second Section

Content of second section.

## Third Section

Content of third section.
`

	test.Run("extract first section", func(test *testing.T) {
		section, error := extract_section_from_content(content, "first-section", "test.md")
		if error != nil {
			test.Fatalf("unexpected error: %v", error)
		}
		if section == nil {
			test.Fatal("section should not be nil")
		}
		if section.Title != "First Section" {
			test.Errorf("expected title 'First Section', got '%s'", section.Title)
		}
		if section.Level != 2 {
			test.Errorf("expected level 2, got %d", section.Level)
		}
		// Should include subsection
		if !contains(section.Content, "Nested content") {
			test.Error("section should include subsection content")
		}
		// Should NOT include second section
		if contains(section.Content, "Content of second section") {
			test.Error("section should not include next section")
		}
	})

	test.Run("extract subsection", func(test *testing.T) {
		section, error := extract_section_from_content(content, "subsection", "test.md")
		if error != nil {
			test.Fatalf("unexpected error: %v", error)
		}
		if section == nil {
			test.Fatal("section should not be nil")
		}
		if section.Title != "Subsection" {
			test.Errorf("expected title 'Subsection', got '%s'", section.Title)
		}
		if section.Level != 3 {
			test.Errorf("expected level 3, got %d", section.Level)
		}
		// Should stop at Second Section (level 2)
		if contains(section.Content, "Content of second section") {
			test.Error("subsection should stop at parent level heading")
		}
	})

	test.Run("extract last section", func(test *testing.T) {
		section, error := extract_section_from_content(content, "third-section", "test.md")
		if error != nil {
			test.Fatalf("unexpected error: %v", error)
		}
		if section == nil {
			test.Fatal("section should not be nil")
		}
		if section.Title != "Third Section" {
			test.Errorf("expected title 'Third Section', got '%s'", section.Title)
		}
		if !contains(section.Content, "Content of third section") {
			test.Error("should include section content")
		}
	})

	test.Run("section not found", func(test *testing.T) {
		section, error := extract_section_from_content(content, "nonexistent", "test.md")
		if error != nil {
			test.Fatalf("unexpected error: %v", error)
		}
		if section != nil {
			test.Error("section should be nil for nonexistent anchor")
		}
	})
}

func TestGenerateAnchor(test *testing.T) {
	cases := []struct {
		input    string
		expected string
	}{
		{"Simple Heading", "simple-heading"},
		{"Heading with CAPS", "heading-with-caps"},
		{"Heading  with   spaces", "heading-with-spaces"},
		{"Heading-with-dashes", "heading-with-dashes"},
		{"Heading: with special! chars?", "heading-with-special-chars"},
		{"+page.server.js", "pageserverjs"},
		{"$state", "state"},
	}

	for _, tc := range cases {
		result := generate_anchor(tc.input)
		if result != tc.expected {
			test.Errorf("generate_anchor(%q) = %q, expected %q", tc.input, result, tc.expected)
		}
	}
}

func TestUpdateHeadingPath(test *testing.T) {
	test.Run("build hierarchy", func(test *testing.T) {
		path := []string{}
		path = update_heading_path(path, 1, "H1")
		if len(path) != 1 || path[0] != "H1" {
			test.Errorf("expected [H1], got %v", path)
		}

		path = update_heading_path(path, 2, "H2")
		if len(path) != 2 || path[1] != "H2" {
			test.Errorf("expected [H1, H2], got %v", path)
		}

		path = update_heading_path(path, 3, "H3")
		if len(path) != 3 || path[2] != "H3" {
			test.Errorf("expected [H1, H2, H3], got %v", path)
		}
	})

	test.Run("reset at same level", func(test *testing.T) {
		path := []string{"H1", "H2-a"}
		path = update_heading_path(path, 2, "H2-b")
		if len(path) != 2 || path[1] != "H2-b" {
			test.Errorf("expected [H1, H2-b], got %v", path)
		}
	})
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
