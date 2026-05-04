package migration_syntax

import (
	"testing"

	"github.com/niconiahi/docudocu/stress/tool"
)

// TestMigrationSyntax verifies that migration syntax changes are found.
//
// Query: "on:click onclick svelte 5"
// Expected: Svelte 5 migration guide with event handler syntax explanation
//
// Svelte 5 changed event handlers from:
//   on:click → onclick
//   on:submit → onsubmit
//
// This is a critical migration query - developers need to find these docs.
func TestMigrationSyntax(t *testing.T) {
	tool.Run(t, tool.Case{
		Name:      "migration_syntax",
		Query:     "on:click onclick svelte 5",
		MaxTokens: 1500,
		MustContain: []string{
			"on:click", // Old event handler syntax
			"onclick",  // New event handler syntax
			"event",    // Event handling context
			"svelte 4", // Migration from Svelte 4
		},
		Notes: "Migration query - finds event handler syntax change from on:click to onclick.",
	})
}
