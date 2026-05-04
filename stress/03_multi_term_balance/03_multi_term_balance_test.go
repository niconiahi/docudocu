package multi_term_balance

import (
	"testing"

	"github.com/niconiahi/docudocu/stress/tool"
)

// TestMultiTermBalance verifies that multi-term queries return balanced results.
//
// Query: "$state $derived runes"
// Expected: Documentation covering BOTH $state AND $derived, not just one
//
// This tests that the search doesn't over-index on one term while
// ignoring others. All three terms ($state, $derived, runes) are
// important Svelte 5 concepts.
func TestMultiTermBalance(t *testing.T) {
	tool.Run(t, tool.Case{
		Name:        "multi_term_balance",
		Query:       "$state $derived runes",
		MaxTokens:   1500,
		MustContain: []string{"$state", "$derived"},
		Notes:       "Both $state AND $derived should appear in results.",
	})
}
