package acronym_expansion

import (
	"testing"

	"github.com/niconiahi/docudocu/stress/tool"
)

// TestAcronymExpansion verifies that common acronyms are not spell-corrected.
//
// Query: "SSR CSR hydration"
// Expected: Server-side rendering, client-side rendering, hydration docs
//
// Acronyms are common in developer queries:
// - SSR = Server-Side Rendering
// - CSR = Client-Side Rendering
// - SPA = Single Page Application
// - HMR = Hot Module Replacement
//
// These should NOT be treated as misspellings (e.g., "SSR" -> "stir").
// The generic solution: uppercase short words (2-6 chars) are likely acronyms.
func TestAcronymExpansion(t *testing.T) {
	tool.Run(t, tool.Case{
		Name:      "acronym_expansion",
		Query:     "SSR CSR hydration",
		MaxTokens: 1500,
		MustContain: []string{
			"ssr",         // SSR page option
			"csr",         // CSR page option
			"hydration",   // Hydration glossary/concept
			"server-side", // Full form explanation
		},
		Notes: "Acronym query - SSR/CSR preserved, returns server/client rendering docs.",
	})
}
