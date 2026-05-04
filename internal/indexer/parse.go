package indexer

import (
	"regexp"
	"strings"
	"unicode"
)

type BlockType int

const (
	BLOCK_HEADING BlockType = iota
	BLOCK_PARAGRAPH
	BLOCK_CODE
)

type Block interface {
	BlockType() BlockType
}

type HeadingBlock struct {
	Level  int
	Text   string
	Anchor string
	Path   []string
}

func (h HeadingBlock) BlockType() BlockType {
	return BLOCK_HEADING
}

type CodeBlock struct {
	Language string
	Content  string
}

func (c CodeBlock) BlockType() BlockType {
	return BLOCK_CODE
}

type ParagraphBlock struct {
	Content string
}

func (p ParagraphBlock) BlockType() BlockType {
	return BLOCK_PARAGRAPH
}

type Document struct {
	FilePath string
	Blocks   []Block
}

var heading_pattern = regexp.MustCompile(`^(#{1,6})\s+(.+)$`)
var code_fence_start = regexp.MustCompile(`^(\x60{3,})(\w*)$`)
var anchor_pattern = regexp.MustCompile(`\{#([^}]+)\}$`)

func Parse(file_path string, content string) (*Document, error) {
	lines := strings.Split(content, "\n")
	var blocks []Block
	var heading_stack []HeadingBlock
	anchor_counts := make(map[string]int)

	i := 0
	for i < len(lines) {
		line := lines[i]

		// Check for code fence
		if match := code_fence_start.FindStringSubmatch(line); match != nil {
			fence := match[1]
			language := match[2]
			code_lines, end_index := extract_code_block(lines, i, fence)

			blocks = append(blocks, CodeBlock{
				Language: language,
				Content:  strings.Join(code_lines, "\n"),
			})
			i = end_index + 1
			continue
		}

		// Check for heading
		if match := heading_pattern.FindStringSubmatch(line); match != nil {
			level := len(match[1])
			text := strings.TrimSpace(match[2])

			// Extract explicit anchor if present: ## Heading {#custom-anchor}
			anchor := ""
			if anchor_match := anchor_pattern.FindStringSubmatch(text); anchor_match != nil {
				anchor = anchor_match[1]
				text = strings.TrimSpace(anchor_pattern.ReplaceAllString(text, ""))
			} else {
				anchor = GenerateAnchor(text)
			}

			// Deduplicate anchor
			anchor = deduplicate_anchor(anchor, anchor_counts)

			// Update heading stack for path
			heading_stack = update_heading_stack(heading_stack, level, text)
			path := build_heading_path(heading_stack)

			blocks = append(blocks, HeadingBlock{
				Level:  level,
				Text:   text,
				Anchor: anchor,
				Path:   path,
			})
			i++
			continue
		}

		// Check for paragraph (non-empty, non-structural line)
		if strings.TrimSpace(line) != "" {
			paragraph_lines, end_index := extract_paragraph(lines, i)
			content := strings.Join(paragraph_lines, "\n")

			if strings.TrimSpace(content) != "" {
				blocks = append(blocks, ParagraphBlock{
					Content: content,
				})
			}
			i = end_index + 1
			continue
		}

		// Skip blank lines
		i++
	}

	return &Document{
		FilePath: file_path,
		Blocks:   blocks,
	}, nil
}

func extract_code_block(lines []string, start int, fence string) ([]string, int) {
	var code_lines []string
	fence_end := regexp.MustCompile(`^` + regexp.QuoteMeta(fence) + `$`)

	for i := start + 1; i < len(lines); i++ {
		if fence_end.MatchString(lines[i]) {
			return code_lines, i
		}
		code_lines = append(code_lines, lines[i])
	}

	// No closing fence found, return rest of document
	return code_lines, len(lines) - 1
}

func extract_paragraph(lines []string, start int) ([]string, int) {
	var paragraph_lines []string

	for i := start; i < len(lines); i++ {
		line := lines[i]

		// Stop at blank line
		if strings.TrimSpace(line) == "" {
			if len(paragraph_lines) == 0 {
				return paragraph_lines, i
			}
			return paragraph_lines, i - 1
		}

		// Stop at heading
		if heading_pattern.MatchString(line) {
			if len(paragraph_lines) == 0 {
				return paragraph_lines, start - 1
			}
			return paragraph_lines, i - 1
		}

		// Stop at code fence
		if code_fence_start.MatchString(line) {
			if len(paragraph_lines) == 0 {
				return paragraph_lines, start - 1
			}
			return paragraph_lines, i - 1
		}

		paragraph_lines = append(paragraph_lines, line)
	}

	return paragraph_lines, len(lines) - 1
}

func GenerateAnchor(text string) string {
	// Lowercase
	anchor := strings.ToLower(text)

	// Replace spaces and underscores with hyphens
	anchor = strings.ReplaceAll(anchor, " ", "-")
	anchor = strings.ReplaceAll(anchor, "_", "-")

	// Remove special characters except hyphens and alphanumerics
	var result strings.Builder
	for _, r := range anchor {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' {
			result.WriteRune(r)
		}
	}
	anchor = result.String()

	// Collapse multiple hyphens
	for strings.Contains(anchor, "--") {
		anchor = strings.ReplaceAll(anchor, "--", "-")
	}

	// Trim leading/trailing hyphens
	anchor = strings.Trim(anchor, "-")

	return anchor
}

func deduplicate_anchor(anchor string, counts map[string]int) string {
	counts[anchor]++
	if counts[anchor] == 1 {
		return anchor
	}
	return anchor + "-" + itoa(counts[anchor]-1)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}

func update_heading_stack(stack []HeadingBlock, level int, text string) []HeadingBlock {
	// Remove all headings at same or lower level
	var new_stack []HeadingBlock
	for _, h := range stack {
		if h.Level < level {
			new_stack = append(new_stack, h)
		}
	}

	// Add current heading
	new_stack = append(new_stack, HeadingBlock{
		Level: level,
		Text:  text,
	})

	return new_stack
}

func build_heading_path(stack []HeadingBlock) []string {
	var path []string
	for _, h := range stack {
		path = append(path, h.Text)
	}
	return path
}
