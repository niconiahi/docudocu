package constraint_query

import (
	"testing"

	"github.com/niconiahi/docudocu/stress/tool"
)

// TestConstraintQuery verifies handling of constraint/negation queries.
//
// Query: "render page without javascript disabled"
// Expected: Prerendering, csr=false, SSR documentation
//
// Users express requirements as constraints:
// - "without JavaScript" -> SSR/prerendering needed
// - "without server" -> static adapter
//
// The word "without" signals a constraint that maps to solutions.
func TestConstraintQuery(t *testing.T) {
	tool.Run(t, tool.Case{
		Name:      "constraint_query",
		Query:     "render page without javascript disabled",
		MaxTokens: 1500,
		MustContain: []string{
			"ssr",        // Server-side rendering
			"prerender",  // Prerendering option
			"javascript", // JavaScript context
			"server",     // Server rendering context
		},
		Notes: "Constraint query - finds SSR/prerendering options for no-JS rendering.",
	})
}
