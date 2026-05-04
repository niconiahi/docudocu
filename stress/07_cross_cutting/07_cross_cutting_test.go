package cross_cutting

import (
	"testing"

	"github.com/niconiahi/docudocu/stress/tool"
)

// TestCrossCutting verifies cross-topic synthesis.
//
// Query: "authentication session cookies"
// Expected: Auth patterns, cookies API, and how they connect
//
// Cross-cutting queries span multiple documentation sections.
// The search should synthesize results from:
// - Authentication best practices
// - Cookies API reference
// - Session management patterns
func TestCrossCutting(t *testing.T) {
	tool.Run(t, tool.Case{
		Name:        "cross_cutting",
		Query:       "authentication session cookies",
		MaxTokens:   1500,
		MustContain: []string{"auth", "session", "cookie"},
		Notes:       "Cross-topic query - should connect auth, session, cookies.",
	})
}
