package framework_crossover

import (
	"testing"

	"github.com/niconiahi/docudocu/stress/tool"
)

// TestFrameworkCrossover verifies that queries using other framework terminology work.
//
// Query: "useEffect equivalent"
// Expected: $effect rune documentation (Svelte's equivalent to React's useEffect)
//
// Many Svelte developers come from React and search using familiar terms:
// - "useEffect equivalent" (React → Svelte)
// - "computed property" (Vue → Svelte)
// - "ngOnInit equivalent" (Angular → Svelte)
//
// The system should map these to Svelte equivalents through semantic similarity.
func TestFrameworkCrossover(t *testing.T) {
	tool.Run(t, tool.Case{
		Name:      "framework_crossover",
		Query:     "useEffect equivalent",
		MaxTokens: 1500,
		MustContain: []string{
			"$effect", // Svelte's equivalent to useEffect
		},
		Notes: "Cross-framework query - React terminology should find Svelte equivalents.",
	})
}
