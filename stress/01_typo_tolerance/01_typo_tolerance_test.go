package typo_tolerance

import (
	"testing"

	"github.com/niconiahi/docudocu/stress/tool"
)

// TestTypoTolerance verifies that typos are handled gracefully.
//
// Query: "rective variables" (typo for "reactive")
// Expected: Results about reactive variables, $state, reactivity
//
// How it works:
// - PreprocessQuery corrects "rective" → "reactive" for embeddings
// - BM25 gets original query but has fuzzy matching
// - Vector search uses corrected embedding
//
// Known issue: BM25 strongly matches "variables" → gets "environment variables" noise
func TestTypoTolerance(t *testing.T) {
	tool.Run(t, tool.Case{
		Name:        "typo_tolerance",
		Query:       "rective variables",
		MaxTokens:   1500,
		MustContain: []string{"reactive", "$state", "reactivity"},
		MustNotContain: []string{
			"environment variables",
			"VERCEL",
			"PORT",
			"HOST",
		},
		Notes: "Typo 'rective' should be corrected to 'reactive'.",
	})
}
