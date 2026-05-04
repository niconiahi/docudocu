package niche_feature

import (
	"testing"

	"github.com/niconiahi/docudocu/stress/tool"
)

// TestNicheFeature verifies retrieval of less common documentation features.
//
// Query: "snapshot restore form state"
// Expected: SvelteKit snapshot API with capture/restore functions
//
// This tests the long tail of documentation coverage:
// - Niche features should be findable
// - Less common docs shouldn't be buried by popular topics
// - Naming collisions (e.g., $state.snapshot vs SvelteKit snapshots) should be handled
func TestNicheFeature(t *testing.T) {
	tool.Run(t, tool.Case{
		Name:      "niche_feature",
		Query:     "snapshot restore form state",
		MaxTokens: 3000, // Increased to include more results
		MustContain: []string{
			"snapshot",  // Snapshot feature
			"ephemeral", // Ephemeral state description
			"capture",   // capture() function from SvelteKit snapshots
			"restore",   // restore() function from SvelteKit snapshots
		},
		Notes: "Niche feature query - finds SvelteKit snapshots with capture/restore for form state.",
	})
}
