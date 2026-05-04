package troubleshooting

import (
	"testing"

	"github.com/niconiahi/docudocu/stress/tool"
)

// TestTroubleshooting verifies debugging/troubleshooting query handling.
//
// Query: "load function running twice"
// Expected: Docs about load function rerun behavior, invalidation
//
// This is a common debugging scenario where a developer notices
// unexpected behavior. The search should find documentation that
// explains WHY this happens, not just what load functions are.
func TestTroubleshooting(t *testing.T) {
	tool.Run(t, tool.Case{
		Name:        "troubleshooting",
		Query:       "load function running twice",
		MaxTokens:   1500,
		MustContain: []string{"load", "rerun", "invalidate"},
		Notes:       "Debugging query - should find load function rerun docs.",
	})
}
