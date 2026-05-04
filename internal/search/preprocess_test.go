package search

import (
	"strings"
	"testing"
)

func TestPreprocessQuery_TypoCorrection(test *testing.T) {
	// Note: This test requires Hunspell dictionaries to be installed
	// If they're not available, the query will be returned unchanged
	query := "rective variables"
	result := PreprocessQuery(query)

	// Either corrected to "reactive" or unchanged if Hunspell unavailable
	if result != "reactive variables" && result != query {
		test.Errorf("Unexpected result: %q", result)
	}
}

func TestPreprocessQuery_PreservesSpecialTokens(test *testing.T) {
	test_cases := []struct {
		query    string
		expected string
	}{
		// Svelte runes should be preserved
		{"$state reactive", "$state reactive"},
		{"$derived value", "$derived value"},
		// Special files should be preserved
		{"+page.svelte routing", "+page.svelte routing"},
		{"+layout.server.ts data", "+layout.server.ts data"},
		// Package names should be preserved
		{"@sveltejs/kit adapter", "@sveltejs/kit adapter"},
		// Event handlers should be preserved
		{"on:click events", "on:click events"},
		{"bind:value input", "bind:value input"},
		// CSS variables should be preserved
		{"--theme-color custom", "--theme-color custom"},
		// File paths should be preserved
		{"src/routes/page.ts", "src/routes/page.ts"},
	}

	for _, tc := range test_cases {
		result := PreprocessQuery(tc.query)
		// Special tokens should be present unchanged in the result
		for _, special := range strings.Fields(tc.expected) {
			if is_special_token(special) && !strings.Contains(result, special) {
				test.Errorf("Query %q: special token %q not preserved in result %q",
					tc.query, special, result)
			}
		}
	}
}

func TestIsSpecialToken(test *testing.T) {
	special_tokens := []string{
		"$state",
		"$derived",
		"$effect",
		"+page.svelte",
		"+layout.server.ts",
		"@sveltejs/kit",
		"@types/node",
		"on:click",
		"bind:value",
		"use:action",
		"--theme-color",
		"--spacing-unit",
		"src/routes",
		"file.ts",
		// Acronyms should be special tokens (not spell-corrected)
		"SSR",
		"CSR",
		"API",
		"HTTP",
		"CLI",
		"JWT",
		"SQL",
		"SPA",
		"HMR",
	}

	for _, token := range special_tokens {
		if !is_special_token(token) {
			test.Errorf("Expected %q to be special token", token)
		}
	}

	regular_tokens := []string{
		"reactive",
		"state",
		"component",
		"function",
		"routing",
		// Lowercase words should NOT be special (should be spell-checked)
		"ssr", // lowercase version
		"api", // lowercase version
	}

	for _, token := range regular_tokens {
		if is_special_token(token) {
			test.Errorf("Expected %q to NOT be special token", token)
		}
	}
}

// mockVocabulary implements Vocabulary interface for testing
type mockVocabulary struct {
	terms map[string]bool
}

func (v *mockVocabulary) HasTerm(term string) bool {
	return v.terms[strings.ToLower(term)]
}

func TestPreprocessQueryWithVocab(test *testing.T) {
	// Create a mock vocabulary with indexed terms
	vocab := &mockVocabulary{
		terms: map[string]bool{
			"ssr":       true, // Server-Side Rendering
			"csr":       true, // Client-Side Rendering
			"hydration": true,
			"svelte":    true,
			"reactive":  true,
		},
	}

	test_cases := []struct {
		query    string
		expected string
		note     string
	}{
		// Words in vocabulary should NOT be corrected
		{"SSR CSR hydration", "SSR CSR hydration", "acronyms in vocab preserved"},
		{"ssr csr hydration", "ssr csr hydration", "lowercase vocab terms preserved"},

		// Typos should still be corrected (if not in vocab)
		// Note: "rective" is not in vocab, so it may be corrected to "reactive"
	}

	for _, tc := range test_cases {
		result := PreprocessQueryWithVocab(tc.query, vocab)
		// Check that vocabulary terms are preserved
		for term := range vocab.terms {
			if strings.Contains(strings.ToLower(tc.query), term) {
				if !strings.Contains(strings.ToLower(result), term) {
					test.Errorf("%s: vocabulary term %q was incorrectly modified in result %q",
						tc.note, term, result)
				}
			}
		}
	}
}

func TestIsAcronym(test *testing.T) {
	acronyms := []string{
		"SSR",    // Server-Side Rendering
		"CSR",    // Client-Side Rendering
		"API",    // Application Programming Interface
		"HTTP",   // Hypertext Transfer Protocol
		"HTTPS",  // HTTP Secure
		"CLI",    // Command Line Interface
		"JWT",    // JSON Web Token
		"SQL",    // Structured Query Language
		"SPA",    // Single Page Application
		"HMR",    // Hot Module Replacement
		"REST",   // Representational State Transfer
		"JSON",   // JavaScript Object Notation
		"XML",    // Extensible Markup Language
		"CSS",    // Cascading Style Sheets
		"HTML",   // Hypertext Markup Language
		"DOM",    // Document Object Model
		"URL",    // Uniform Resource Locator
		"URI",    // Uniform Resource Identifier
	}

	for _, word := range acronyms {
		if !is_acronym(word) {
			test.Errorf("Expected %q to be detected as acronym", word)
		}
	}

	not_acronyms := []string{
		"reactive",  // Regular word
		"ssr",       // Lowercase - not typical acronym format
		"Ssr",       // Mixed case
		"A",         // Too short
		"ABCDEFGH",  // Too long (>6)
		"API123",    // Contains numbers
		"MY-API",    // Contains hyphen
	}

	for _, word := range not_acronyms {
		if is_acronym(word) {
			test.Errorf("Expected %q to NOT be detected as acronym", word)
		}
	}
}
