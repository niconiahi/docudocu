package non_existent

import (
	"testing"

	"github.com/niconiahi/docudocu/stress/tool"
)

// TestNonExistent verifies graceful handling of missing topics.
//
// Query: "graphql integration"
// Expected: Weak/no strong matches, ideally with confidence indication
//
// When a user searches for something that isn't documented,
// the system should:
// 1. Not crash or error
// 2. Return tangentially related results (like integration guides)
// 3. Ideally indicate that no strong match was found
//
// Known issue: Currently returns unrelated results without
// signaling that GraphQL isn't specifically documented.
func TestNonExistent(t *testing.T) {
	tool.Run(t, tool.Case{
		Name:        "non_existent",
		Query:       "graphql integration",
		MaxTokens:   1500,
		MustContain: []string{}, // Empty - no strong matches expected
		Notes:       "Non-existent feature - should indicate weak/no matches.",
	})
}
