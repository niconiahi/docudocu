package search

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/niconiahi/docudocu/internal/storage"
)

// Section represents a complete documentation section
type Section struct {
	Title       string   // The heading text
	Level       int      // Heading level (1-6)
	Anchor      string   // URL anchor
	Content     string   // Full section content including heading
	FilePath    string   // Source file path
	HeadingPath []string // Full heading hierarchy
}

// ExtractSection reads a markdown file and extracts a complete section by anchor
func ExtractSection(target_id string, version string, file_path string, anchor string) (*Section, error) {
	// Build full path to the markdown file
	docs_dir := storage.VersionDocsDir(target_id, version)
	full_path := filepath.Join(docs_dir, file_path)

	// Read the file
	content, error := os.ReadFile(full_path)
	if error != nil {
		return nil, error
	}

	return extract_section_from_content(string(content), anchor, file_path)
}

// extract_section_from_content parses markdown and extracts section by anchor
func extract_section_from_content(content string, target_anchor string, file_path string) (*Section, error) {
	lines := strings.Split(content, "\n")
	heading_regex := regexp.MustCompile(`^(#{1,6})\s+(.+)$`)

	var section_start int = -1
	var section_level int
	var section_title string
	var heading_path []string

	// First pass: find the target heading and build heading path
	for i, line := range lines {
		match := heading_regex.FindStringSubmatch(line)
		if match == nil {
			continue
		}

		level := len(match[1])
		title := strings.TrimSpace(match[2])
		anchor := generate_anchor(title)

		// Update heading path
		heading_path = update_heading_path(heading_path, level, title)

		if anchor == target_anchor || strings.EqualFold(anchor, target_anchor) {
			section_start = i
			section_level = level
			section_title = title
			break
		}
	}

	if section_start == -1 {
		// Anchor not found, try partial match
		for i, line := range lines {
			match := heading_regex.FindStringSubmatch(line)
			if match == nil {
				continue
			}

			title := strings.TrimSpace(match[2])
			anchor := generate_anchor(title)

			if strings.Contains(strings.ToLower(anchor), strings.ToLower(target_anchor)) ||
				strings.Contains(strings.ToLower(target_anchor), strings.ToLower(anchor)) {
				section_start = i
				section_level = len(match[1])
				section_title = title
				heading_path = update_heading_path(heading_path, section_level, title)
				break
			}
		}
	}

	if section_start == -1 {
		return nil, nil // Section not found
	}

	// Second pass: find where the section ends
	section_end := len(lines)
	for i := section_start + 1; i < len(lines); i++ {
		match := heading_regex.FindStringSubmatch(lines[i])
		if match == nil {
			continue
		}

		level := len(match[1])
		// Section ends at same level or higher (smaller number = higher)
		if level <= section_level {
			section_end = i
			break
		}
	}

	// Extract section content
	section_lines := lines[section_start:section_end]
	section_content := strings.TrimSpace(strings.Join(section_lines, "\n"))

	return &Section{
		Title:       section_title,
		Level:       section_level,
		Anchor:      target_anchor,
		Content:     section_content,
		FilePath:    file_path,
		HeadingPath: heading_path,
	}, nil
}

// ExtractSectionByHeading extracts a section by matching heading text
func ExtractSectionByHeading(target_id string, version string, file_path string, heading_text string) (*Section, error) {
	anchor := generate_anchor(heading_text)
	return ExtractSection(target_id, version, file_path, anchor)
}

// ListSections returns all sections in a markdown file
func ListSections(target_id string, version string, file_path string) ([]Section, error) {
	docs_dir := storage.VersionDocsDir(target_id, version)
	full_path := filepath.Join(docs_dir, file_path)

	file, error := os.Open(full_path)
	if error != nil {
		return nil, error
	}
	defer file.Close()

	heading_regex := regexp.MustCompile(`^(#{1,6})\s+(.+)$`)
	var sections []Section
	var heading_path []string

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		match := heading_regex.FindStringSubmatch(line)
		if match == nil {
			continue
		}

		level := len(match[1])
		title := strings.TrimSpace(match[2])
		anchor := generate_anchor(title)
		heading_path = update_heading_path(heading_path, level, title)

		sections = append(sections, Section{
			Title:       title,
			Level:       level,
			Anchor:      anchor,
			FilePath:    file_path,
			HeadingPath: append([]string{}, heading_path...),
		})
	}

	return sections, scanner.Err()
}

// generate_anchor creates a URL anchor from heading text
func generate_anchor(heading string) string {
	// Convert to lowercase
	anchor := strings.ToLower(heading)

	// Remove special characters except hyphens and spaces
	var result strings.Builder
	for _, r := range anchor {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == ' ' || r == '-' {
			result.WriteRune(r)
		}
	}

	// Replace spaces with hyphens
	anchor = strings.ReplaceAll(result.String(), " ", "-")

	// Remove multiple consecutive hyphens
	for strings.Contains(anchor, "--") {
		anchor = strings.ReplaceAll(anchor, "--", "-")
	}

	// Trim leading/trailing hyphens
	anchor = strings.Trim(anchor, "-")

	return anchor
}

// update_heading_path maintains the heading hierarchy
func update_heading_path(path []string, level int, title string) []string {
	// Trim path to current level - 1
	if level-1 < len(path) {
		path = path[:level-1]
	}

	// Pad with empty strings if needed
	for len(path) < level-1 {
		path = append(path, "")
	}

	// Add current heading
	path = append(path, title)

	return path
}
