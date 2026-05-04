package search

import (
	"strings"
	"unicode"

	"github.com/niconiahi/docudocu/internal/search/wordforms"
)

// Vocabulary is an interface for checking if terms exist in indexed content.
// This allows preprocessing to avoid spell-correcting valid terms that appear
// in the documentation, making the solution completely generic across libraries.
type Vocabulary interface {
	HasTerm(term string) bool
}

// PreprocessQuery corrects typos in a query before embedding.
// This ensures vector search receives corrected terms while BM25 uses
// its own fuzzy matching on the original query.
// Note: This version has no vocabulary context - use PreprocessQueryWithVocab
// when you have access to the indexed vocabulary for better results.
func PreprocessQuery(query string) string {
	return PreprocessQueryWithVocab(query, nil)
}

// PreprocessQueryWithVocab corrects typos using indexed vocabulary context.
// If a word exists in the indexed documentation, it won't be spell-corrected.
// This is the preferred method when you have access to the BM25 index.
func PreprocessQueryWithVocab(query string, vocab Vocabulary) string {
	expander, error := wordforms.New()
	if error != nil {
		// If expander fails, return original query
		return query
	}
	defer expander.Close()

	return preprocess_with_expander(query, expander, vocab)
}

// preprocess_with_expander uses the wordforms expander to correct typos.
// If vocab is provided, words that exist in the indexed content are preserved.
func preprocess_with_expander(query string, expander *wordforms.Expander, vocab Vocabulary) string {
	words := strings.Fields(query)
	corrected := make([]string, 0, len(words))

	for _, word := range words {
		// Preserve special tokens (runes, file paths, etc.)
		if is_special_token(word) {
			corrected = append(corrected, word)
			continue
		}

		// If word exists in indexed vocabulary, preserve it (most robust check)
		// This is generic - works for ANY library's terminology
		if vocab != nil && vocab.HasTerm(word) {
			corrected = append(corrected, word)
			continue
		}

		// Try to get spelling correction
		correction := get_spelling_correction(word, expander)
		if correction != "" && correction != strings.ToLower(word) {
			corrected = append(corrected, correction)
		} else {
			corrected = append(corrected, word)
		}
	}

	return strings.Join(corrected, " ")
}

// is_special_token checks if a word is a special dev token that shouldn't be spell-checked.
func is_special_token(word string) bool {
	// Acronyms: SSR, CSR, API, HTTP, CLI, etc. (generic detection)
	if is_acronym(word) {
		return true
	}

	// Runes/sigils: $state, $derived, etc.
	if strings.HasPrefix(word, "$") {
		return true
	}

	// Special files: +page.svelte, +layout.svelte
	if strings.HasPrefix(word, "+") {
		return true
	}

	// Package names: @sveltejs/kit
	if strings.HasPrefix(word, "@") {
		return true
	}

	// Event handlers: on:click, bind:value
	if strings.Contains(word, ":") {
		return true
	}

	// CSS variables: --theme-color
	if strings.HasPrefix(word, "--") {
		return true
	}

	// File paths
	if strings.Contains(word, "/") || strings.Contains(word, ".") {
		return true
	}

	// camelCase programming identifiers: useEffect, useState, componentDidMount
	// These are common in React/Vue/Angular and should be preserved for cross-framework queries
	if is_camel_case(word) {
		return true
	}

	return false
}

// is_camel_case detects camelCase programming identifiers.
// Examples: useEffect, useState, componentDidMount, fetchData
// These are common in React/Vue/Angular and should be preserved.
func is_camel_case(word string) bool {
	if len(word) < 2 {
		return false
	}

	// Must start with lowercase
	runes := []rune(word)
	if !unicode.IsLower(runes[0]) {
		return false
	}

	// Must have at least one uppercase letter after the first char
	has_upper := false
	for _, r := range runes[1:] {
		if unicode.IsUpper(r) {
			has_upper = true
			break
		}
	}

	return has_upper
}

// is_acronym detects potential acronyms generically.
// Acronyms are typically short (2-5 chars) and ALL UPPERCASE.
// This works for ANY acronym: SSR, CSR, API, HTTP, JWT, CLI, SQL, etc.
func is_acronym(word string) bool {
	// Must be at least 2 characters
	if len(word) < 2 {
		return false
	}

	// Typical acronyms are 2-5 characters
	// Allow up to 6 to catch things like GRAPHQL
	if len(word) > 6 {
		return false
	}

	// Check if all characters are uppercase letters
	for _, char := range word {
		if !unicode.IsUpper(char) {
			return false
		}
	}

	return true
}

// get_spelling_correction uses the expander's Hunspell to get spelling suggestions.
func get_spelling_correction(word string, expander *wordforms.Expander) string {
	// Get expanded forms - if there are correction suggestions, the word is misspelled
	expanded := expander.Expand(strings.ToLower(word))

	// Look for CORRECTION_WEIGHT - these are actual spell corrections (not stems of valid words)
	for _, expansion := range expanded {
		if expansion.Weight == wordforms.CORRECTION_WEIGHT {
			// Return first correction suggestion
			return expansion.Token
		}
	}

	return ""
}
