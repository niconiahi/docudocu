package comparison

import (
	"testing"

	"github.com/niconiahi/docudocu/stress/tool"
)

// TestComparison verifies handling of comparison/difference queries.
//
// Query: "difference page.js page.server.js"
// Expected: The "Universal vs server" comparison documentation
//
// Comparison queries are common when developers need to choose
// between similar options. The search should find documentation
// that directly compares the two options.
func TestComparison(t *testing.T) {
	tool.Run(t, tool.Case{
		Name:        "comparison",
		Query:       "difference page.js page.server.js",
		MaxTokens:   1500,
		MustContain: []string{"universal", "server", "+page"},
		Notes:       "Comparison query - should find universal vs server docs.",
	})
}
