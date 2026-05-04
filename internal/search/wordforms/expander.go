// Package wordforms provides linguistic word form expansion using lemmatization,
// Hunspell morphological analysis, and stemming fallback.
package wordforms

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/aaaton/golem/v4"
	"github.com/aaaton/golem/v4/dicts/en"
	"github.com/kljensen/snowball"
	"github.com/niconiahi/docudocu/internal/hunspell"
)

// Expansion weights for BM25 scoring
const (
	EXACT_WEIGHT      = 1.0  // Original term
	LEMMA_WEIGHT      = 0.9  // Lemmatized form
	HUNSPELL_WEIGHT   = 0.7  // Hunspell stems (for valid words)
	CORRECTION_WEIGHT = 0.65 // Hunspell spell correction suggestions (for misspelled words)
	STEMMER_WEIGHT    = 0.5  // Snowball stemmer fallback
)

// ExpandedToken represents a token with its expansion weight.
type ExpandedToken struct {
	Token  string
	Weight float64
}

// Expander provides linguistic word form expansion.
type Expander struct {
	lemmatizer *golem.Lemmatizer
	hunspell   *hunspell.Hunspell
}

// New creates a new Expander with golem lemmatization and Hunspell.
// If Hunspell dictionaries are not found, the expander will work without Hunspell.
func New() (*Expander, error) {
	// Initialize golem lemmatizer
	lemmatizer, error := golem.New(en.New())
	if error != nil {
		return nil, error
	}

	// Try to find Hunspell dictionaries
	hunspell_instance := try_load_hunspell()

	return &Expander{
		lemmatizer: lemmatizer,
		hunspell:   hunspell_instance,
	}, nil
}

// Close releases resources used by the Expander.
func (expander *Expander) Close() {
	if expander.hunspell != nil {
		expander.hunspell.Close()
	}
}

// Normalize returns the lemmatized (base) form of a word.
// For example: "running" -> "run", "configured" -> "configure"
func (expander *Expander) Normalize(token string) string {
	token = strings.ToLower(token)

	// Use golem for lemmatization
	lemma := expander.lemmatizer.Lemma(token)
	if lemma != "" && lemma != token {
		return lemma
	}

	return token
}

// Expand returns the token along with its word form variants and their weights.
// The pipeline is:
// 1. Original token (weight 1.0)
// 2. Lemmatized form (weight 0.9)
// 3. Hunspell suggestions if misspelled (weight 0.7)
// 4. Snowball stem as fallback (weight 0.5)
func (expander *Expander) Expand(token string) []ExpandedToken {
	token = strings.ToLower(token)
	seen := make(map[string]bool)
	var result []ExpandedToken

	// 1. Add original token
	result = append(result, ExpandedToken{Token: token, Weight: EXACT_WEIGHT})
	seen[token] = true

	// 2. Add lemmatized form
	lemma := expander.lemmatizer.Lemma(token)
	if lemma != "" && !seen[lemma] {
		result = append(result, ExpandedToken{Token: lemma, Weight: LEMMA_WEIGHT})
		seen[lemma] = true
	}

	// 3. Try Hunspell analysis/suggestions
	if expander.hunspell != nil {
		// If word is spelled correctly, get stems and suggestions
		if expander.hunspell.Spell(token) {
			// Get Hunspell stems
			stems := expander.hunspell.Stem(token)
			for _, stem := range stems {
				stem = strings.ToLower(stem)
				if !seen[stem] {
					result = append(result, ExpandedToken{Token: stem, Weight: HUNSPELL_WEIGHT})
					seen[stem] = true
				}
			}
		} else {
			// Word might be misspelled, get suggestions
			suggestions := expander.hunspell.Suggest(token)
			// Only take top 3 suggestions
			max_suggestions := 3
			if len(suggestions) < max_suggestions {
				max_suggestions = len(suggestions)
			}
			for i := 0; i < max_suggestions; i++ {
				suggestion := strings.ToLower(suggestions[i])
				if !seen[suggestion] {
					// Use CORRECTION_WEIGHT to distinguish from HUNSPELL_WEIGHT (stems)
					result = append(result, ExpandedToken{Token: suggestion, Weight: CORRECTION_WEIGHT})
					seen[suggestion] = true
				}
			}
		}
	}

	// 4. Add snowball stem as fallback (especially for technical terms)
	stem, error := snowball.Stem(token, "english", true)
	if error == nil && stem != "" && !seen[stem] {
		result = append(result, ExpandedToken{Token: stem, Weight: STEMMER_WEIGHT})
		seen[stem] = true
	}

	return result
}

// ExpandSimple returns just the token strings without weights.
// This is a convenience method for simple use cases.
func (expander *Expander) ExpandSimple(token string) []string {
	expanded := expander.Expand(token)
	result := make([]string, len(expanded))
	for i, exp := range expanded {
		result[i] = exp.Token
	}
	return result
}

// try_load_hunspell attempts to load Hunspell dictionaries from common locations.
func try_load_hunspell() *hunspell.Hunspell {
	// Common dictionary locations
	locations := []string{
		filepath.Join(os.Getenv("HOME"), "Library", "Spelling"),  // macOS user
		"/Library/Spelling",                                       // macOS system
		"/opt/homebrew/share/hunspell",                           // macOS Homebrew ARM
		"/usr/local/share/hunspell",                               // macOS Homebrew Intel
		"/usr/share/hunspell",                                     // Linux
		"/usr/share/myspell",                                      // Linux alternative
	}

	for _, location := range locations {
		aff_path := filepath.Join(location, "en_US.aff")
		dic_path := filepath.Join(location, "en_US.dic")

		if _, error := os.Stat(aff_path); error == nil {
			if _, error := os.Stat(dic_path); error == nil {
				hunspell_instance, error := hunspell.New(aff_path, dic_path)
				if error == nil {
					return hunspell_instance
				}
			}
		}
	}

	return nil
}
