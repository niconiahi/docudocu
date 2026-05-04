package api_parameter_lookup

import (
	"testing"

	"github.com/niconiahi/docudocu/stress/tool"
)

// TestAPIParameterLookup verifies API reference queries work correctly.
//
// Query: "cookies.set options path domain"
// Expected: cookies.set API documentation with parameter details
//
// Developers frequently need to look up specific function parameters.
// The challenge is that "options" is a generic term that appears in many
// unrelated contexts (compiler options, adapter options, etc.).
//
// The vocabulary-based preprocessing helps by preserving domain-specific
// terms that exist in the indexed documentation.
func TestAPIParameterLookup(t *testing.T) {
	tool.Run(t, tool.Case{
		Name:      "api_parameter_lookup",
		Query:     "cookies.set options path domain",
		MaxTokens: 1500,
		MustContain: []string{
			"cookie", // Cookies documentation
			"path",   // Path parameter (required in SvelteKit 2)
			"set",    // cookies.set method
		},
		Notes: "API parameter query - finds cookies.set API with path option documentation.",
	})
}
