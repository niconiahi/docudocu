package indexer

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
	"strings"
)

type NormalizedContent struct {
	Content     string
	ContentHash string
}

var code_fence_pattern = regexp.MustCompile("(?m)^```")

// frontmatter_pattern matches YAML frontmatter at the start of a document.
// Format: ---\n...\n---\n (must start at beginning of document)
var frontmatter_pattern = regexp.MustCompile(`(?s)^---\n.*?\n---\n?`)

func Normalize(raw []byte) NormalizedContent {
	content := string(raw)

	// Step 1: Convert CRLF to LF
	content = strings.ReplaceAll(content, "\r\n", "\n")

	// Step 2: Strip YAML frontmatter (metadata like title, description)
	content = strip_frontmatter(content)

	// Step 3: Remove trailing whitespace from lines (preserving code blocks)
	content = remove_trailing_whitespace(content)

	// Step 4: Collapse multiple blank lines (max 2 consecutive)
	content = collapse_blank_lines(content)

	// Step 5: Trim leading/trailing whitespace from document
	content = strings.TrimSpace(content)

	// Step 6: Ensure single trailing newline
	content = content + "\n"

	// Generate hash
	hash := sha256.Sum256([]byte(content))
	content_hash := hex.EncodeToString(hash[:])

	return NormalizedContent{
		Content:     content,
		ContentHash: content_hash,
	}
}

func remove_trailing_whitespace(content string) string {
	lines := strings.Split(content, "\n")
	in_code_block := false

	for i, line := range lines {
		// Check for code fence
		if code_fence_pattern.MatchString(line) {
			in_code_block = !in_code_block
		}

		// Only remove trailing whitespace outside code blocks
		if !in_code_block {
			lines[i] = strings.TrimRight(line, " \t")
		}
	}

	return strings.Join(lines, "\n")
}

func collapse_blank_lines(content string) string {
	lines := strings.Split(content, "\n")
	var result []string
	blank_count := 0
	in_code_block := false

	for _, line := range lines {
		// Check for code fence
		if code_fence_pattern.MatchString(line) {
			in_code_block = !in_code_block
		}

		// Inside code blocks, preserve everything
		if in_code_block {
			result = append(result, line)
			blank_count = 0
			continue
		}

		is_blank := strings.TrimSpace(line) == ""

		if is_blank {
			blank_count++
			// Allow max 2 consecutive blank lines
			if blank_count <= 2 {
				result = append(result, line)
			}
		} else {
			blank_count = 0
			result = append(result, line)
		}
	}

	return strings.Join(result, "\n")
}

// strip_frontmatter removes YAML frontmatter from the beginning of a document.
// Frontmatter is metadata enclosed by --- delimiters at the start of the file.
func strip_frontmatter(content string) string {
	return frontmatter_pattern.ReplaceAllString(content, "")
}
