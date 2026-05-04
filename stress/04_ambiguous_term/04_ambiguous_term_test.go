package ambiguous_term

import (
	"testing"

	"github.com/niconiahi/docudocu/stress/tool"
)

// TestAmbiguousTerm verifies domain-specific disambiguation.
//
// Query: "store"
// Expected: Svelte stores (writable, readable, derived), NOT browser storage
//
// The word "store" is ambiguous:
// - Svelte stores (svelte/store module)
// - Browser storage (localStorage, sessionStorage)
// - Generic data stores
//
// In the Svelte documentation context, "store" should prioritize
// the svelte/store module documentation.
func TestAmbiguousTerm(t *testing.T) {
	tool.Run(t, tool.Case{
		Name:        "ambiguous_term",
		Query:       "store",
		MaxTokens:   1500,
		MustContain: []string{"svelte/store", "writable", "readable"},
		MustNotContain: []string{
			"localStorage",
			"sessionStorage",
			"hydration", // Should NOT return hydration docs for "store" query
		},
		Notes: "Should find Svelte stores, not browser storage or tangential topics like hydration.",
	})
}
