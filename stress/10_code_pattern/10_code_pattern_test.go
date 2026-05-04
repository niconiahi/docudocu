package code_pattern

import (
	"testing"

	"github.com/niconiahi/docudocu/stress/tool"
)

// TestCodePattern verifies that code snippets can be used as search queries.
//
// Query: "$effect(() => { })"
// Expected: $effect rune documentation with callback examples
//
// Developers often paste code snippets when searching:
// - Code from their editor
// - Syntax patterns they've seen
// - Unfamiliar code they encountered
//
// The system must handle special characters ($, (), =>, {}) correctly.
func TestCodePattern(t *testing.T) {
	tool.Run(t, tool.Case{
		Name:      "code_pattern",
		Query:     "$effect(() => { })",
		MaxTokens: 1500,
		MustContain: []string{
			"$effect",  // The $effect rune
			"callback", // Or "function" - callback pattern
			"cleanup",  // Cleanup function documentation
		},
		Notes: "Code pattern query - $effect rune with callback syntax should be found.",
	})
}
