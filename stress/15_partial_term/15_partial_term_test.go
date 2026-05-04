package partial_term

import (
	"testing"

	"github.com/niconiahi/docudocu/stress/tool"
)

// TestPartialTerm verifies that natural descriptions match exact API names.
//
// Query: "preload data before navigation"
// Expected: preloadData function documentation from $app/navigation
//
// Users often don't know exact API names:
// - "preload data" instead of `preloadData`
// - "go to page" instead of `goto`
// - "invalidate cache" instead of `invalidate`
//
// The system should match partial/approximate terms to exact API names.
func TestPartialTerm(t *testing.T) {
	tool.Run(t, tool.Case{
		Name:      "partial_term",
		Query:     "preload data before navigation",
		MaxTokens: 1500,
		MustContain: []string{
			"preload",    // Preload concept
			"navigation", // Navigation module
			"data",       // Data preloading
		},
		Notes: "Partial term query - 'preload data' should find preloadData API.",
	})
}
