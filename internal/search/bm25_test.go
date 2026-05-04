package search

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewBM25Index(test *testing.T) {
	index := NewBM25Index()
	if index.Count() != 0 {
		test.Errorf("Expected empty index, got count %d", index.Count())
	}
}

func TestBM25Index_Add(test *testing.T) {
	index := NewBM25Index()

	index.Add("chunk1", "This is a test document about Svelte")

	if index.Count() != 1 {
		test.Errorf("Expected count 1, got %d", index.Count())
	}

	if !index.Has("chunk1") {
		test.Error("Expected chunk1 to exist")
	}
}

func TestBM25Index_AddBatch(test *testing.T) {
	index := NewBM25Index()

	items := []BM25Item{
		{ChunkID: "c1", Content: "First document"},
		{ChunkID: "c2", Content: "Second document"},
		{ChunkID: "c3", Content: "Third document"},
	}

	index.AddBatch(items)

	if index.Count() != 3 {
		test.Errorf("Expected count 3, got %d", index.Count())
	}
}

func TestBM25Index_Delete(test *testing.T) {
	index := NewBM25Index()
	index.Add("chunk1", "First document about testing")
	index.Add("chunk2", "Second document about coding")

	index.Delete("chunk1")

	if index.Count() != 1 {
		test.Errorf("Expected count 1 after delete, got %d", index.Count())
	}

	if index.Has("chunk1") {
		test.Error("chunk1 should be deleted")
	}

	if !index.Has("chunk2") {
		test.Error("chunk2 should still exist")
	}
}

func TestBM25Index_Clear(test *testing.T) {
	index := NewBM25Index()
	index.Add("chunk1", "First document")
	index.Add("chunk2", "Second document")

	index.Clear()

	if index.Count() != 0 {
		test.Errorf("Expected count 0 after clear, got %d", index.Count())
	}
}

func TestBM25Index_Search_Basic(test *testing.T) {
	index := NewBM25Index()

	index.Add("svelte-doc", "Svelte is a framework for building web applications. Svelte compiles components.")
	index.Add("react-doc", "React is a library for building user interfaces. React uses virtual DOM.")
	index.Add("vue-doc", "Vue is a progressive framework. Vue has reactive data binding.")

	results := index.Search("svelte framework", 3)

	if len(results) == 0 {
		test.Fatal("Expected at least one result")
	}

	// Svelte doc should rank highest
	if results[0].ChunkID != "svelte-doc" {
		test.Errorf("Expected 'svelte-doc' first, got %q", results[0].ChunkID)
	}

	// Score should be positive
	if results[0].Score <= 0 {
		test.Errorf("Expected positive score, got %f", results[0].Score)
	}
}

func TestBM25Index_Search_TopK(test *testing.T) {
	index := NewBM25Index()

	for i := 0; i < 10; i++ {
		index.Add("chunk"+string(rune('0'+i)), "document content with common words")
	}

	results := index.Search("document content", 3)

	if len(results) != 3 {
		test.Errorf("Expected 3 results, got %d", len(results))
	}
}

func TestBM25Index_Search_Empty(test *testing.T) {
	index := NewBM25Index()

	results := index.Search("test query", 10)

	if results != nil && len(results) != 0 {
		test.Errorf("Expected empty results, got %d", len(results))
	}
}

func TestBM25Index_Search_NoMatches(test *testing.T) {
	index := NewBM25Index()
	index.Add("chunk1", "apple banana cherry")

	results := index.Search("xyzabc completely unrelated", 10)

	if len(results) != 0 {
		test.Errorf("Expected 0 results for non-matching query, got %d", len(results))
	}
}

func TestBM25Index_Search_TopKLargerThanCount(test *testing.T) {
	index := NewBM25Index()
	index.Add("c1", "test document one")
	index.Add("c2", "test document two")

	results := index.Search("test", 100)

	if len(results) != 2 {
		test.Errorf("Expected 2 results (all available), got %d", len(results))
	}
}

func TestBM25Index_SaveLoad(test *testing.T) {
	temp_dir := test.TempDir()
	path := filepath.Join(temp_dir, "bm25.gob")

	// Create and populate index
	index1 := NewBM25Index()
	index1.Add("chunk1", "Svelte is a modern framework with $state runes")
	index1.Add("chunk2", "React uses hooks like useState and useEffect")

	// Save
	error := index1.Save(path)
	if error != nil {
		test.Fatalf("Save failed: %v", error)
	}

	// Verify file exists
	if _, error := os.Stat(path); os.IsNotExist(error) {
		test.Fatal("Index file not created")
	}

	// Load into new index
	index2 := NewBM25Index()
	error = index2.Load(path)
	if error != nil {
		test.Fatalf("Load failed: %v", error)
	}

	// Verify count
	if index2.Count() != 2 {
		test.Errorf("Expected count 2, got %d", index2.Count())
	}

	// Verify data integrity through search
	results := index2.Search("svelte", 1)
	if len(results) == 0 || results[0].ChunkID != "chunk1" {
		test.Error("Search after load returned unexpected results")
	}
}

func TestBM25Index_LoadNonExistent(test *testing.T) {
	index := NewBM25Index()
	error := index.Load("/nonexistent/path/bm25.gob")

	if error != nil {
		test.Errorf("Load of nonexistent file should not error, got: %v", error)
	}

	if index.Count() != 0 {
		test.Errorf("Expected empty index, got count %d", index.Count())
	}
}

// Tokenizer tests

func TestTokenize_BasicWords(test *testing.T) {
	tokens := Tokenize("The quick brown fox jumps")

	if len(tokens) == 0 {
		test.Fatal("Expected tokens, got none")
	}

	// Should include lowercase versions
	has_quick := false
	for _, t := range tokens {
		if t == "quick" {
			has_quick = true
			break
		}
	}
	if !has_quick {
		test.Errorf("Expected 'quick' in tokens, got %v", tokens)
	}
}

func TestTokenize_SvelteRunes(test *testing.T) {
	tokens := Tokenize("Use $state and $derived for reactive state")

	has_state := false
	has_derived := false
	for _, t := range tokens {
		if t == "$state" {
			has_state = true
		}
		if t == "$derived" {
			has_derived = true
		}
	}

	if !has_state {
		test.Errorf("Expected '$state' in tokens, got %v", tokens)
	}
	if !has_derived {
		test.Errorf("Expected '$derived' in tokens, got %v", tokens)
	}
}

func TestTokenize_SvelteFiles(test *testing.T) {
	tokens := Tokenize("Create +page.svelte and +layout.server.ts files")

	has_page := false
	has_layout := false
	for _, t := range tokens {
		if t == "+page.svelte" {
			has_page = true
		}
		if t == "+layout.server.ts" {
			has_layout = true
		}
	}

	if !has_page {
		test.Errorf("Expected '+page.svelte' in tokens, got %v", tokens)
	}
	if !has_layout {
		test.Errorf("Expected '+layout.server.ts' in tokens, got %v", tokens)
	}
}

func TestTokenize_PackageNames(test *testing.T) {
	tokens := Tokenize("Install @sveltejs/kit and @types/node")

	has_kit := false
	has_types := false
	for _, t := range tokens {
		if t == "@sveltejs/kit" {
			has_kit = true
		}
		if t == "@types/node" {
			has_types = true
		}
	}

	if !has_kit {
		test.Errorf("Expected '@sveltejs/kit' in tokens, got %v", tokens)
	}
	if !has_types {
		test.Errorf("Expected '@types/node' in tokens, got %v", tokens)
	}
}

func TestTokenize_EventDirectives(test *testing.T) {
	tokens := Tokenize("Use on:click and bind:value for interactivity")

	has_onclick := false
	has_bind := false
	for _, t := range tokens {
		if t == "on:click" {
			has_onclick = true
		}
		if t == "bind:value" {
			has_bind = true
		}
	}

	if !has_onclick {
		test.Errorf("Expected 'on:click' in tokens, got %v", tokens)
	}
	if !has_bind {
		test.Errorf("Expected 'bind:value' in tokens, got %v", tokens)
	}
}

func TestTokenize_CSSVariables(test *testing.T) {
	tokens := Tokenize("Set --theme-color and --spacing-unit")

	has_color := false
	has_spacing := false
	for _, t := range tokens {
		if t == "--theme-color" {
			has_color = true
		}
		if t == "--spacing-unit" {
			has_spacing = true
		}
	}

	if !has_color {
		test.Errorf("Expected '--theme-color' in tokens, got %v", tokens)
	}
	if !has_spacing {
		test.Errorf("Expected '--spacing-unit' in tokens, got %v", tokens)
	}
}

func TestTokenize_SnippetSyntax(test *testing.T) {
	tokens := Tokenize("Use {#each} and {@render} for templating")

	has_each := false
	has_render := false
	for _, t := range tokens {
		if t == "{#each" {
			has_each = true
		}
		if t == "{@render" {
			has_render = true
		}
	}

	if !has_each {
		test.Errorf("Expected '{#each' in tokens, got %v", tokens)
	}
	if !has_render {
		test.Errorf("Expected '{@render' in tokens, got %v", tokens)
	}
}

func TestTokenize_EmptyString(test *testing.T) {
	tokens := Tokenize("")

	if len(tokens) != 0 {
		test.Errorf("Expected empty tokens, got %v", tokens)
	}
}

func TestTokenize_CompoundTerms(test *testing.T) {
	tokens := Tokenize("Use cookies.set to set a cookie with $state.snapshot")

	has_cookies_set := false
	has_state_snapshot := false
	for _, t := range tokens {
		if t == "cookies.set" {
			has_cookies_set = true
		}
		if t == "$state.snapshot" {
			has_state_snapshot = true
		}
	}

	if !has_cookies_set {
		test.Errorf("Expected 'cookies.set' in tokens, got %v", tokens)
	}

	if !has_state_snapshot {
		test.Errorf("Expected '$state.snapshot' in tokens, got %v", tokens)
	}
}

func TestTokenize_CompoundTermsWithParens(test *testing.T) {
	// Real doc example: cookies.set(name, value, options)
	tokens := Tokenize("use cookies.set(name, value, options) instead")

	has_cookies_set := false
	for _, t := range tokens {
		if t == "cookies.set" {
			has_cookies_set = true
		}
	}

	if !has_cookies_set {
		test.Errorf("Expected 'cookies.set' in tokens from parens context, got %v", tokens)
	}
}

func TestTokenize_QueryWithCompoundTerm(test *testing.T) {
	// The actual query from Test 12
	tokens := Tokenize("cookies.set options path domain")

	has_cookies_set := false
	for _, t := range tokens {
		if t == "cookies.set" {
			has_cookies_set = true
		}
	}

	if !has_cookies_set {
		test.Errorf("Expected 'cookies.set' in query tokens, got %v", tokens)
	}
}

func TestTokenize_CaseInsensitive(test *testing.T) {
	tokens := Tokenize("SVELTE Svelte svelte")

	count := 0
	for _, t := range tokens {
		if t == "svelte" {
			count++
		}
	}

	// Should only appear once after deduplication
	if count != 1 {
		test.Errorf("Expected 'svelte' once (deduplicated), got %d times", count)
	}
}

func TestBM25Index_SearchRanking(test *testing.T) {
	index := NewBM25Index()

	// Document with term appearing multiple times should rank higher
	index.Add("high-tf", "svelte svelte svelte is great for svelte developers")
	index.Add("low-tf", "svelte is one option among many frameworks")

	results := index.Search("svelte", 2)

	if len(results) < 2 {
		test.Fatal("Expected 2 results")
	}

	// Higher term frequency should score higher
	if results[0].ChunkID != "high-tf" {
		test.Errorf("Expected 'high-tf' (more term occurrences) to rank first, got %q", results[0].ChunkID)
	}
}

func TestBM25Index_IDFScoring(test *testing.T) {
	index := NewBM25Index()

	// "the" appears in all docs (low IDF), "unique" only in one (high IDF)
	index.Add("common", "the framework is the best")
	index.Add("unique-doc", "unique rare special term here")
	index.Add("another", "the other the option")

	// Search for rare term should find the unique doc
	results := index.Search("unique", 3)

	if len(results) == 0 {
		test.Fatal("Expected at least one result")
	}

	if results[0].ChunkID != "unique-doc" {
		test.Errorf("Expected unique-doc first, got %q", results[0].ChunkID)
	}
}

// Fuzzy matching tests

func TestLevenshteinDistance_Identical(test *testing.T) {
	distance := LevenshteinDistance("hello", "hello")
	if distance != 0 {
		test.Errorf("Expected 0 for identical strings, got %d", distance)
	}
}

func TestLevenshteinDistance_Empty(test *testing.T) {
	tests := []struct {
		a, b     string
		expected int
	}{
		{"", "", 0},
		{"", "abc", 3},
		{"abc", "", 3},
	}

	for _, tc := range tests {
		distance := LevenshteinDistance(tc.a, tc.b)
		if distance != tc.expected {
			test.Errorf("LevenshteinDistance(%q, %q) = %d, expected %d", tc.a, tc.b, distance, tc.expected)
		}
	}
}

func TestLevenshteinDistance_SingleEdit(test *testing.T) {
	tests := []struct {
		a, b     string
		expected int
	}{
		{"cat", "bat", 1},     // substitution
		{"cat", "cart", 1},    // insertion
		{"cart", "cat", 1},    // deletion
		{"rective", "reactive", 1}, // the typo from stress test
	}

	for _, tc := range tests {
		distance := LevenshteinDistance(tc.a, tc.b)
		if distance != tc.expected {
			test.Errorf("LevenshteinDistance(%q, %q) = %d, expected %d", tc.a, tc.b, distance, tc.expected)
		}
	}
}

func TestLevenshteinDistance_MultipleEdits(test *testing.T) {
	tests := []struct {
		a, b     string
		expected int
	}{
		{"kitten", "sitting", 3},
		{"hello", "world", 4},
		{"abc", "xyz", 3},
	}

	for _, tc := range tests {
		distance := LevenshteinDistance(tc.a, tc.b)
		if distance != tc.expected {
			test.Errorf("LevenshteinDistance(%q, %q) = %d, expected %d", tc.a, tc.b, distance, tc.expected)
		}
	}
}

func TestFindFuzzyMatches_Basic(test *testing.T) {
	index := NewBM25Index()
	index.Add("reactive-doc", "reactive variables and reactive state in Svelte")
	index.Add("routing-doc", "routing in SvelteKit handles page routing")

	// "rective" should match "reactive"
	matches := index.FindFuzzyMatches("rective")

	if len(matches) == 0 {
		test.Fatal("Expected fuzzy matches for 'rective'")
	}

	found_reactive := false
	for _, m := range matches {
		if m.Token == "reactive" {
			found_reactive = true
			if m.Distance != 1 {
				test.Errorf("Expected distance 1 for reactive, got %d", m.Distance)
			}
		}
	}

	if !found_reactive {
		test.Errorf("Expected 'reactive' in fuzzy matches, got %v", matches)
	}
}

func TestFindFuzzyMatches_ShortTokensIgnored(test *testing.T) {
	index := NewBM25Index()
	index.Add("doc", "ab cd ef")

	// Short tokens (< 4 chars) should not be fuzzy matched
	matches := index.FindFuzzyMatches("ac")
	if len(matches) != 0 {
		test.Errorf("Expected no matches for short token, got %v", matches)
	}
}

func TestFindFuzzyMatches_ExactMatchExcluded(test *testing.T) {
	index := NewBM25Index()
	index.Add("doc", "reactive state management")

	// Exact matches should not be in fuzzy results
	matches := index.FindFuzzyMatches("reactive")

	for _, m := range matches {
		if m.Token == "reactive" {
			test.Error("Exact match 'reactive' should not be in fuzzy results")
		}
	}
}

func TestFindFuzzyMatches_MaxCandidates(test *testing.T) {
	index := NewBM25Index()
	// Add many similar words
	index.Add("d1", "test1 test2 test3 test4 test5 test6 test7 test8")

	matches := index.FindFuzzyMatches("tests")

	if len(matches) > FUZZY_MAX_CANDIDATES {
		test.Errorf("Expected max %d candidates, got %d", FUZZY_MAX_CANDIDATES, len(matches))
	}
}

func TestSearchWithFuzzy_TypoCorrection(test *testing.T) {
	index := NewBM25Index()

	// Add documents about reactive variables
	index.Add("reactive-doc", "Reactive variables are the foundation of Svelte reactivity")
	index.Add("env-doc", "Environment variables are configured in .env files")

	// Search with typo "rective" instead of "reactive"
	results := index.SearchWithFuzzy("rective variables", 5)

	if len(results) == 0 {
		test.Fatal("Expected results for fuzzy query")
	}

	// Reactive doc should rank high because "rective" fuzzy matches "reactive"
	// and "variables" exact matches in both
	found_reactive_doc := false
	for i, r := range results {
		if r.ChunkID == "reactive-doc" && i < 3 { // Should be in top 3
			found_reactive_doc = true
			break
		}
	}

	if !found_reactive_doc {
		chunk_ids := make([]string, len(results))
		for i, r := range results {
			chunk_ids[i] = r.ChunkID
		}
		test.Errorf("Expected 'reactive-doc' in top results for typo query, got %v", chunk_ids)
	}
}

func TestSearchWithFuzzy_ExactMatchPreferred(test *testing.T) {
	index := NewBM25Index()

	index.Add("exact", "routing in SvelteKit")
	index.Add("fuzzy", "rooting for the team")

	// Exact match should score higher than fuzzy
	results := index.SearchWithFuzzy("routing", 2)

	if len(results) == 0 {
		test.Fatal("Expected results")
	}

	if results[0].ChunkID != "exact" {
		test.Errorf("Expected exact match first, got %q", results[0].ChunkID)
	}
}

func TestSearchWithFuzzy_EmptyIndex(test *testing.T) {
	index := NewBM25Index()
	results := index.SearchWithFuzzy("test query", 10)

	if results != nil && len(results) != 0 {
		test.Errorf("Expected empty results for empty index, got %d", len(results))
	}
}

func TestSearchWithFuzzy_NoMatches(test *testing.T) {
	index := NewBM25Index()
	index.Add("doc", "completely unrelated content")

	// Query with no exact or fuzzy matches
	results := index.SearchWithFuzzy("xyzabc123", 10)

	if len(results) != 0 {
		test.Errorf("Expected 0 results for non-matching query, got %d", len(results))
	}
}
