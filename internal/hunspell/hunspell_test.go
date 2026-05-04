package hunspell

import (
	"os"
	"path/filepath"
	"testing"
)

func get_dictionary_paths() (string, string) {
	// Try common dictionary locations
	locations := []string{
		filepath.Join(os.Getenv("HOME"), "Library", "Spelling"),  // macOS user
		"/Library/Spelling",                                       // macOS system
		"/usr/share/hunspell",                                     // Linux
		"/usr/share/myspell",                                      // Linux alternative
	}

	for _, location := range locations {
		aff_path := filepath.Join(location, "en_US.aff")
		dic_path := filepath.Join(location, "en_US.dic")

		if _, error := os.Stat(aff_path); error == nil {
			if _, error := os.Stat(dic_path); error == nil {
				return aff_path, dic_path
			}
		}
	}

	return "", ""
}

func TestNew(test *testing.T) {
	aff_path, dic_path := get_dictionary_paths()
	if aff_path == "" {
		test.Skip("English dictionary not found")
	}

	hunspell, error := New(aff_path, dic_path)
	if error != nil {
		test.Fatalf("Failed to create Hunspell: %v", error)
	}
	defer hunspell.Close()

	if hunspell.handle == nil {
		test.Error("Handle should not be nil")
	}
}

func TestSpell(test *testing.T) {
	aff_path, dic_path := get_dictionary_paths()
	if aff_path == "" {
		test.Skip("English dictionary not found")
	}

	hunspell, error := New(aff_path, dic_path)
	if error != nil {
		test.Fatalf("Failed to create Hunspell: %v", error)
	}
	defer hunspell.Close()

	// Test correct words
	correct_words := []string{"hello", "world", "configure", "running"}
	for _, word := range correct_words {
		if !hunspell.Spell(word) {
			test.Errorf("Expected '%s' to be spelled correctly", word)
		}
	}

	// Test misspelled words
	misspelled_words := []string{"helo", "wrld", "configuree"}
	for _, word := range misspelled_words {
		if hunspell.Spell(word) {
			test.Errorf("Expected '%s' to be misspelled", word)
		}
	}
}

func TestStem(test *testing.T) {
	aff_path, dic_path := get_dictionary_paths()
	if aff_path == "" {
		test.Skip("English dictionary not found")
	}

	hunspell, error := New(aff_path, dic_path)
	if error != nil {
		test.Fatalf("Failed to create Hunspell: %v", error)
	}
	defer hunspell.Close()

	test_cases := []struct {
		word     string
		expected []string
	}{
		{"running", []string{"run"}},
		{"configured", []string{"configure"}},
		{"books", []string{"book"}},
	}

	for _, test_case := range test_cases {
		stems := hunspell.Stem(test_case.word)
		test.Logf("Stem(%q) = %v", test_case.word, stems)

		if len(stems) == 0 {
			test.Logf("Warning: No stems found for '%s'", test_case.word)
		}
	}
}

func TestSuggest(test *testing.T) {
	aff_path, dic_path := get_dictionary_paths()
	if aff_path == "" {
		test.Skip("English dictionary not found")
	}

	hunspell, error := New(aff_path, dic_path)
	if error != nil {
		test.Fatalf("Failed to create Hunspell: %v", error)
	}
	defer hunspell.Close()

	suggestions := hunspell.Suggest("configuree")
	test.Logf("Suggest(\"configuree\") = %v", suggestions)

	if len(suggestions) == 0 {
		test.Log("Warning: No suggestions for 'configuree'")
	}
}

func TestAnalyze(test *testing.T) {
	aff_path, dic_path := get_dictionary_paths()
	if aff_path == "" {
		test.Skip("English dictionary not found")
	}

	hunspell, error := New(aff_path, dic_path)
	if error != nil {
		test.Fatalf("Failed to create Hunspell: %v", error)
	}
	defer hunspell.Close()

	words := []string{"running", "configured", "books", "better"}
	for _, word := range words {
		analysis := hunspell.Analyze(word)
		test.Logf("Analyze(%q) = %v", word, analysis)
	}
}

func TestGenerate(test *testing.T) {
	aff_path, dic_path := get_dictionary_paths()
	if aff_path == "" {
		test.Skip("English dictionary not found")
	}

	hunspell, error := New(aff_path, dic_path)
	if error != nil {
		test.Fatalf("Failed to create Hunspell: %v", error)
	}
	defer hunspell.Close()

	// Generate plural form based on another word's morphology
	forms := hunspell.Generate("book", "cats")
	test.Logf("Generate(\"book\", \"cats\") = %v", forms)

	// Generate past tense
	forms = hunspell.Generate("run", "walked")
	test.Logf("Generate(\"run\", \"walked\") = %v", forms)
}
