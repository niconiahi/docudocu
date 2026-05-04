package search

import (
	"encoding/json"
	"fmt"
	"strings"
)

const (
	DEFAULT_MAX_TOKENS = 2000
	CHARS_PER_TOKEN    = 4 // Rough approximation
)

type FormatConfig struct {
	MaxTokens       int  // Max tokens in output (default: 2000)
	IncludeCitation bool // Include source citation (default: true)
	IncludeScores   bool // Include scores for debugging (default: false)
}

func DefaultFormatConfig() FormatConfig {
	return FormatConfig{
		MaxTokens:       DEFAULT_MAX_TOKENS,
		IncludeCitation: true,
		IncludeScores:   false,
	}
}

type FormattedContext struct {
	Context       string  // Formatted markdown for LLM
	Query         string
	Source        string
	ResultCount   int
	Truncated     bool
	MaxConfidence float64 // Highest confidence score (0-1)
	LowConfidence bool    // True if results are weak matches
}

// FormatContext formats search results into LLM-ready markdown context
func FormatContext(results []SearchResult, query string, source string, config FormatConfig) FormattedContext {
	if len(results) == 0 {
		return FormattedContext{
			Context:       "No relevant documentation found.",
			Query:         query,
			Source:        source,
			ResultCount:   0,
			Truncated:     false,
			MaxConfidence: 0.0,
			LowConfidence: true,
		}
	}

	// Compute confidence metrics
	max_confidence := GetMaxConfidence(results)
	low_confidence := HasLowConfidence(results)

	var builder strings.Builder
	max_chars := config.MaxTokens * CHARS_PER_TOKEN
	truncated := false
	included_count := 0

	// Add low confidence warning if applicable
	if low_confidence {
		builder.WriteString("**Note:** No strong matches found for this query. The results below may be tangentially related.\n\n---\n\n")
	}

	for i, result := range results {
		// Format this chunk
		chunk_text := format_single_result(result, config, i+1)

		// Check if adding this chunk would exceed limit
		if builder.Len()+len(chunk_text) > max_chars {
			truncated = true
			break
		}

		builder.WriteString(chunk_text)
		included_count++
	}

	return FormattedContext{
		Context:       strings.TrimSpace(builder.String()),
		Query:         query,
		Source:        source,
		ResultCount:   included_count,
		Truncated:     truncated,
		MaxConfidence: max_confidence,
		LowConfidence: low_confidence,
	}
}

func format_single_result(result SearchResult, config FormatConfig, index int) string {
	var builder strings.Builder

	// Header with heading path and confidence tier
	title := format_heading_path(result.HeadingPath)
	if title == "" {
		var error error
		title, error = extract_title_from_path(result.FilePath)
		if error != nil {
			title = result.FilePath // Use raw path as last resort
		}
	}

	// Add confidence tier to header
	confidence_tier := get_confidence_tier(result.Confidence)
	builder.WriteString(fmt.Sprintf("## [%d] %s (%s)\n", index, title, confidence_tier))

	// Citation
	if config.IncludeCitation {
		citation := format_citation(result.FilePath, result.Anchor)
		builder.WriteString(fmt.Sprintf("Source: %s\n", citation))
	}

	// Score and confidence details (debug mode)
	if config.IncludeScores {
		builder.WriteString(fmt.Sprintf("Score: %.3f | Confidence: %.0f%%\n", result.Score, result.Confidence*100))
	}

	builder.WriteString("\n")

	// Content
	builder.WriteString(result.Content)
	builder.WriteString("\n\n---\n\n")

	return builder.String()
}

func format_heading_path(heading_path []string) string {
	if len(heading_path) == 0 {
		return ""
	}
	return strings.Join(heading_path, " > ")
}

// get_confidence_tier returns a human-readable confidence tier
func get_confidence_tier(confidence float64) string {
	if confidence >= CONFIDENCE_HIGH_THRESHOLD {
		return "High confidence"
	} else if confidence >= CONFIDENCE_LOW_THRESHOLD {
		return "Medium confidence"
	}
	return "Low confidence"
}

func format_citation(file_path string, anchor string) string {
	citation := file_path
	if anchor != "" {
		citation = citation + "#" + anchor
	}
	return citation
}

func extract_title_from_path(file_path string) (string, error) {
	if file_path == "" {
		return "", fmt.Errorf("file_path is empty")
	}

	parts := strings.Split(file_path, "/")
	filename := parts[len(parts)-1]
	if filename == "" {
		return "", fmt.Errorf("filename is empty in path: %s", file_path)
	}

	// Remove .md extension
	if strings.HasSuffix(filename, ".md") {
		filename = filename[:len(filename)-3]
	}

	// Convert kebab-case to Title Case
	words := strings.Split(filename, "-")
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}

	return strings.Join(words, " "), nil
}

// FormatForCLI formats search results for CLI display (simpler format)
func FormatForCLI(results []SearchResult, show_content bool) string {
	if len(results) == 0 {
		return "No results found."
	}

	var builder strings.Builder

	// Add low confidence warning if applicable
	if HasLowConfidence(results) {
		builder.WriteString("Note: No strong matches found for this query.\n\n")
	}

	for i, result := range results {
		// Result number and title
		title := format_heading_path(result.HeadingPath)
		if title == "" {
			var error error
			title, error = extract_title_from_path(result.FilePath)
			if error != nil {
				title = result.FilePath // Use raw path as last resort
			}
		}

		builder.WriteString(fmt.Sprintf("[%d] %s\n", i+1, title))
		builder.WriteString(fmt.Sprintf("    File: %s\n", result.FilePath))
		builder.WriteString(fmt.Sprintf("    Score: %.3f | Confidence: %.0f%%\n", result.Score, result.Confidence*100))

		if show_content {
			preview := truncate_content_safely(result.Content, 200)
			// Indent content preview
			lines := strings.Split(preview, "\n")
			for _, line := range lines {
				builder.WriteString(fmt.Sprintf("    %s\n", line))
			}
		}

		builder.WriteString("\n")
	}

	return strings.TrimSpace(builder.String())
}

// FormatAsJSON formats search results as JSON for machine consumption
func FormatAsJSON(results []SearchResult, query string, source string) (string, error) {
	output := struct {
		Query   string         `json:"query"`
		Source  string         `json:"source"`
		Count   int            `json:"count"`
		Results []SearchResult `json:"results"`
	}{
		Query:   query,
		Source:  source,
		Count:   len(results),
		Results: results,
	}

	bytes, error := json.MarshalIndent(output, "", "  ")
	if error != nil {
		return "", error
	}

	return string(bytes), nil
}

// truncate_content_safely truncates content without breaking code fences
func truncate_content_safely(content string, max_chars int) string {
	if len(content) <= max_chars {
		return content
	}

	// Check if content starts with a code fence
	if strings.HasPrefix(content, "```") {
		// Find the closing fence
		lines := strings.Split(content, "\n")
		if len(lines) > 1 {
			// Find closing fence
			closing_idx := -1
			for i := 1; i < len(lines); i++ {
				if strings.HasPrefix(strings.TrimSpace(lines[i]), "```") {
					closing_idx = i
					break
				}
			}

			if closing_idx > 0 {
				// Code block is closed - truncate the code content inside
				// Keep first few lines and add ... before closing fence
				code_block := strings.Join(lines[:closing_idx+1], "\n")
				if len(code_block) <= max_chars {
					// Full code block fits, truncate after it
					remaining := content[len(code_block):]
					if len(remaining) > 0 {
						return code_block + "\n..."
					}
					return code_block
				}

				// Code block is too long - truncate inside and close it
				preview_lines := 5 // Show first 5 lines of code
				if closing_idx < preview_lines {
					preview_lines = closing_idx
				}

				result := strings.Join(lines[:preview_lines], "\n")
				result += "\n    ...\n```"
				return result
			}
		}
	}

	// Check if truncation point is inside a code fence
	truncated := content[:max_chars]
	open_fences := strings.Count(truncated, "```")

	// If odd number of fences, we're inside a code block
	if open_fences%2 == 1 {
		// Find the last fence and truncate before it
		last_fence := strings.LastIndex(truncated, "```")
		if last_fence > 0 {
			return strings.TrimSpace(content[:last_fence]) + "\n..."
		}
	}

	return truncated + "..."
}
