package conceptual_query

import (
	"testing"

	"github.com/niconiahi/docudocu/stress/tool"
)

// TestConceptualQuery verifies semantic understanding of abstract concepts.
//
// Query: "share state between components"
// Expected: Context API, stores, props, module state patterns
//
// This tests the system's ability to understand intent rather than
// just matching keywords. The query doesn't mention specific APIs
// but should find relevant documentation about state sharing.
func TestConceptualQuery(t *testing.T) {
	tool.Run(t, tool.Case{
		Name:        "conceptual_query",
		Query:       "share state between components",
		MaxTokens:   1500,
		MustContain: []string{"context", "state", "store", "module"},
		Notes:       "Conceptual query - should find state sharing patterns.",
	})
}
