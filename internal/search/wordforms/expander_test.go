package wordforms

import (
	"testing"
)

func TestNew(test *testing.T) {
	expander, error := New()
	if error != nil {
		test.Fatalf("Failed to create Expander: %v", error)
	}
	defer expander.Close()

	if expander.lemmatizer == nil {
		test.Error("Lemmatizer should not be nil")
	}

	// Hunspell may or may not be available depending on system
	if expander.hunspell != nil {
		test.Log("Hunspell loaded successfully")
	} else {
		test.Log("Hunspell not available (dictionaries not found)")
	}
}

func TestNormalize(test *testing.T) {
	expander, error := New()
	if error != nil {
		test.Fatalf("Failed to create Expander: %v", error)
	}
	defer expander.Close()

	test_cases := []struct {
		input    string
		expected string
	}{
		{"running", "run"},
		{"configured", "configure"},
		{"books", "book"},
		{"better", "good"},
		{"mice", "mouse"},
		{"walking", "walk"},
		{"tests", "test"},
	}

	for _, test_case := range test_cases {
		result := expander.Normalize(test_case.input)
		test.Logf("Normalize(%q) = %q (expected %q)", test_case.input, result, test_case.expected)

		if result != test_case.expected {
			test.Errorf("Normalize(%q) = %q, want %q", test_case.input, result, test_case.expected)
		}
	}
}

func TestExpand(test *testing.T) {
	expander, error := New()
	if error != nil {
		test.Fatalf("Failed to create Expander: %v", error)
	}
	defer expander.Close()

	words := []string{
		"configuring",
		"routing",
		"running",
		"tests",
		"kubernetes", // Technical term - should use stemmer
	}

	for _, word := range words {
		expanded := expander.Expand(word)
		test.Logf("Expand(%q):", word)
		for _, exp := range expanded {
			test.Logf("  - %q (weight: %.1f)", exp.Token, exp.Weight)
		}
	}
}

func TestExpandSimple(test *testing.T) {
	expander, error := New()
	if error != nil {
		test.Fatalf("Failed to create Expander: %v", error)
	}
	defer expander.Close()

	tokens := expander.ExpandSimple("configuring")
	test.Logf("ExpandSimple(\"configuring\") = %v", tokens)

	if len(tokens) == 0 {
		test.Error("Expected at least one token")
	}

	// First token should always be the original
	if tokens[0] != "configuring" {
		test.Errorf("First token should be 'configuring', got %q", tokens[0])
	}
}

func TestExpandWeights(test *testing.T) {
	expander, error := New()
	if error != nil {
		test.Fatalf("Failed to create Expander: %v", error)
	}
	defer expander.Close()

	expanded := expander.Expand("running")

	// Verify weight ordering: exact > lemma > hunspell > stemmer
	for i := 1; i < len(expanded); i++ {
		if expanded[i].Weight > expanded[i-1].Weight {
			test.Errorf("Weights should be non-increasing: %v has weight %.1f after %.1f",
				expanded[i].Token, expanded[i].Weight, expanded[i-1].Weight)
		}
	}
}

func TestExpandTechnicalTerm(test *testing.T) {
	expander, error := New()
	if error != nil {
		test.Fatalf("Failed to create Expander: %v", error)
	}
	defer expander.Close()

	// Technical terms not in dictionary should still get stemmed
	expanded := expander.Expand("kubernetes")
	test.Logf("Expand(\"kubernetes\") = %v", expanded)

	// Should have at least the original and stem
	if len(expanded) < 2 {
		test.Log("Warning: kubernetes expansion has fewer than 2 forms")
	}
}

func TestExpandMisspelled(test *testing.T) {
	expander, error := New()
	if error != nil {
		test.Fatalf("Failed to create Expander: %v", error)
	}
	defer expander.Close()

	// Misspelled word should get suggestions from Hunspell
	expanded := expander.Expand("configuree")
	test.Logf("Expand(\"configuree\"):")
	for _, exp := range expanded {
		test.Logf("  - %q (weight: %.1f)", exp.Token, exp.Weight)
	}

	// Should include "configure" as a suggestion
	found_configure := false
	for _, exp := range expanded {
		if exp.Token == "configure" {
			found_configure = true
			break
		}
	}

	if expander.hunspell != nil && !found_configure {
		test.Error("Expected 'configure' in suggestions for 'configuree'")
	}
}
