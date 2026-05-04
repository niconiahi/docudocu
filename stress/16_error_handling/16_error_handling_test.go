package error_handling

import (
	"testing"

	"github.com/niconiahi/docudocu/stress/tool"
)

// TestErrorHandling verifies that error code queries find handling documentation.
//
// Query: "500 error handle server"
// Expected: handleError hook, +error.svelte, error handling docs
//
// Developers search when errors occur:
// - "500 error" - server crashed, how to handle?
// - "404 page" - how to customize?
// - "error boundary" - how to catch errors?
//
// This is solution-oriented (how to handle) not diagnostic (why did it happen).
func TestErrorHandling(t *testing.T) {
	tool.Run(t, tool.Case{
		Name:      "error_handling",
		Query:     "500 error handle server",
		MaxTokens: 1500,
		MustContain: []string{
			"error",  // Error handling concept
			"handle", // Handle/handling
		},
		Notes: "Error handling query - should find handleError hook and error page docs.",
	})
}
