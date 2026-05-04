package search

import (
	"testing"

	"github.com/niconiahi/docudocu/internal/db"
	"github.com/niconiahi/docudocu/internal/indexer"
)

func setup_test_indexes(test *testing.T) (*BM25Index, *VectorIndex, *db.Database) {
	test.Helper()

	// Create in-memory database
	database, error := db.OpenMemory()
	if error != nil {
		test.Fatalf("failed to open database: %v", error)
	}

	// Create indexes
	bm25 := NewBM25Index()
	vector := NewVectorIndex()

	return bm25, vector, database
}

func add_test_chunk(test *testing.T, bm25 *BM25Index, vector *VectorIndex, database *db.Database, chunk_id string, content string, embedding []float32) {
	test.Helper()

	// Add to BM25
	bm25.Add(chunk_id, content)

	// Add to vector
	vector.Add(chunk_id, embedding)

	// Add to database
	chunk := &indexer.Chunk{
		ID:          chunk_id,
		TargetID:    "test",
		Version:     "1.0.0",
		FilePath:    "docs/" + chunk_id + ".md",
		HeadingPath: []string{"Test", chunk_id},
		Anchor:      chunk_id,
		Content:     content,
		ContentHash: chunk_id + "_hash",
		HasCode:     false,
		TokenCount:  len(Tokenize(content)),
	}
	database.SaveChunk(chunk)
}

func TestHybridSearcher_Search(test *testing.T) {
	bm25, vector, database := setup_test_indexes(test)
	defer database.Close()

	// Add test chunks (content must be > 50 chars to pass MIN_CONTENT_CHARS filter)
	// Chunk 1: High BM25 score for "state", medium vector similarity
	add_test_chunk(test, bm25, vector, database, "chunk1",
		"The $state rune creates reactive state in Svelte components. Use it to declare variables that update the DOM automatically when changed.",
		[]float32{0.8, 0.2, 0.1, 0.0})

	// Chunk 2: Medium BM25 score, high vector similarity
	add_test_chunk(test, bm25, vector, database, "chunk2",
		"Reactive variables update the DOM automatically when their values change. This is the core of Svelte's reactivity system.",
		[]float32{0.9, 0.3, 0.1, 0.0})

	// Chunk 3: Low BM25 score, low vector similarity
	add_test_chunk(test, bm25, vector, database, "chunk3",
		"Svelte files use the .svelte extension for components. Each file can contain script, markup, and style sections.",
		[]float32{0.1, 0.1, 0.1, 0.9})

	searcher := NewHybridSearcher(bm25, vector, database)

	// Query embedding similar to chunk2
	query_embedding := []float32{0.85, 0.25, 0.15, 0.0}

	results, error := searcher.Search("state reactive", query_embedding, 3, 0.5)
	if error != nil {
		test.Fatalf("search failed: %v", error)
	}

	if len(results) != 3 {
		test.Errorf("expected 3 results, got %d", len(results))
	}

	// With equal weighting, chunk1 and chunk2 should be top results
	top_ids := make(map[string]bool)
	for i := 0; i < 2 && i < len(results); i++ {
		top_ids[results[i].ChunkID] = true
	}

	if !top_ids["chunk1"] && !top_ids["chunk2"] {
		test.Errorf("expected chunk1 or chunk2 in top 2, got %v", results)
	}
}

func TestHybridSearcher_AlphaZero_BM25Only(test *testing.T) {
	bm25, vector, database := setup_test_indexes(test)
	defer database.Close()

	// Chunk 1: High BM25, low vector (content must be > 50 chars)
	add_test_chunk(test, bm25, vector, database, "chunk1",
		"The $state rune is mentioned many times: $state $state $state. This creates reactive state variables in your components.",
		[]float32{0.1, 0.1, 0.1, 0.1})

	// Chunk 2: Low BM25, high vector (content must be > 50 chars)
	add_test_chunk(test, bm25, vector, database, "chunk2",
		"This is completely unrelated content that talks about something else entirely different from reactive programming.",
		[]float32{0.9, 0.9, 0.9, 0.9})

	searcher := NewHybridSearcher(bm25, vector, database)
	query_embedding := []float32{0.9, 0.9, 0.9, 0.9}

	// alpha=0 means BM25 only
	results, error := searcher.Search("state", query_embedding, 2, 0.0)
	if error != nil {
		test.Fatalf("search failed: %v", error)
	}

	if len(results) < 1 {
		test.Fatal("expected at least 1 result")
	}

	// With alpha=0, chunk1 should be first (highest BM25 score)
	if results[0].ChunkID != "chunk1" {
		test.Errorf("expected chunk1 first with alpha=0, got %s", results[0].ChunkID)
	}
}

func TestHybridSearcher_AlphaOne_VectorOnly(test *testing.T) {
	bm25, vector, database := setup_test_indexes(test)
	defer database.Close()

	// Chunk 1: High BM25, low vector similarity (different direction from query)
	add_test_chunk(test, bm25, vector, database, "chunk1",
		"The $state rune is mentioned many times: $state $state $state. This creates reactive state variables in your components.",
		[]float32{1.0, 0.0, 0.0, 0.0})

	// Chunk 2: Low BM25, high vector similarity (same direction as query)
	add_test_chunk(test, bm25, vector, database, "chunk2",
		"This is completely unrelated content that talks about something else entirely different from reactive programming.",
		[]float32{0.0, 1.0, 0.0, 0.0})

	searcher := NewHybridSearcher(bm25, vector, database)
	// Query in same direction as chunk2
	query_embedding := []float32{0.0, 1.0, 0.0, 0.0}

	// alpha=1 means vector only
	results, error := searcher.Search("state", query_embedding, 2, 1.0)
	if error != nil {
		test.Fatalf("search failed: %v", error)
	}

	if len(results) < 1 {
		test.Fatal("expected at least 1 result")
	}

	// With alpha=1, chunk2 should be first (highest vector similarity)
	if results[0].ChunkID != "chunk2" {
		test.Errorf("expected chunk2 first with alpha=1, got %s", results[0].ChunkID)
	}
}

func TestHybridSearcher_Deduplication(test *testing.T) {
	bm25, vector, database := setup_test_indexes(test)
	defer database.Close()

	// Single chunk that appears in both indexes (content must be > 50 chars)
	add_test_chunk(test, bm25, vector, database, "chunk1",
		"The $state rune creates reactive state in Svelte components. Use it to manage component state effectively.",
		[]float32{0.8, 0.2, 0.1, 0.1})

	searcher := NewHybridSearcher(bm25, vector, database)
	query_embedding := []float32{0.8, 0.2, 0.1, 0.1}

	results, error := searcher.Search("state", query_embedding, 10, 0.5)
	if error != nil {
		test.Fatalf("search failed: %v", error)
	}

	// Should only appear once
	if len(results) != 1 {
		test.Errorf("expected 1 result (deduplicated), got %d", len(results))
	}
}

func TestHybridSearcher_EmptyResults(test *testing.T) {
	bm25, vector, database := setup_test_indexes(test)
	defer database.Close()

	searcher := NewHybridSearcher(bm25, vector, database)
	query_embedding := []float32{0.5, 0.5, 0.5, 0.5}

	results, error := searcher.Search("nonexistent query", query_embedding, 10, 0.5)
	if error != nil {
		test.Fatalf("search failed: %v", error)
	}

	if len(results) != 0 {
		test.Errorf("expected 0 results for empty index, got %d", len(results))
	}
}

func TestHybridSearcher_SearchBM25Only(test *testing.T) {
	bm25, vector, database := setup_test_indexes(test)
	defer database.Close()

	add_test_chunk(test, bm25, vector, database, "chunk1",
		"The $state rune creates reactive state in Svelte components. It automatically updates the DOM when values change.",
		[]float32{0.5, 0.5, 0.5, 0.5})

	searcher := NewHybridSearcher(bm25, vector, database)

	results, error := searcher.SearchBM25Only("$state", 10)
	if error != nil {
		test.Fatalf("search failed: %v", error)
	}

	if len(results) != 1 {
		test.Errorf("expected 1 result, got %d", len(results))
	}

	if results[0].ChunkID != "chunk1" {
		test.Errorf("expected chunk1, got %s", results[0].ChunkID)
	}
}

func TestHybridSearcher_SearchVectorOnly(test *testing.T) {
	bm25, vector, database := setup_test_indexes(test)
	defer database.Close()

	add_test_chunk(test, bm25, vector, database, "chunk1",
		"Some content about Svelte components and how they work together to build interactive user interfaces.",
		[]float32{0.9, 0.1, 0.0, 0.0})

	add_test_chunk(test, bm25, vector, database, "chunk2",
		"Other content about SvelteKit routing and how to create dynamic pages with server-side rendering.",
		[]float32{0.1, 0.9, 0.0, 0.0})

	searcher := NewHybridSearcher(bm25, vector, database)

	// Query similar to chunk1
	results, error := searcher.SearchVectorOnly([]float32{0.85, 0.15, 0.0, 0.0}, 10)
	if error != nil {
		test.Fatalf("search failed: %v", error)
	}

	if len(results) != 2 {
		test.Errorf("expected 2 results, got %d", len(results))
	}

	if results[0].ChunkID != "chunk1" {
		test.Errorf("expected chunk1 first, got %s", results[0].ChunkID)
	}
}

func TestHybridSearcher_ResultMetadata(test *testing.T) {
	bm25, vector, database := setup_test_indexes(test)
	defer database.Close()

	add_test_chunk(test, bm25, vector, database, "chunk1",
		"This content includes code examples and demonstrates how to use various features in your Svelte components effectively.",
		[]float32{0.5, 0.5, 0.5, 0.5})

	searcher := NewHybridSearcher(bm25, vector, database)

	results, error := searcher.Search("code", []float32{0.5, 0.5, 0.5, 0.5}, 10, 0.5)
	if error != nil {
		test.Fatalf("search failed: %v", error)
	}

	if len(results) != 1 {
		test.Fatalf("expected 1 result, got %d", len(results))
	}

	result := results[0]

	// Check metadata is populated
	if result.FilePath == "" {
		test.Error("FilePath should be populated")
	}

	if len(result.HeadingPath) == 0 {
		test.Error("HeadingPath should be populated")
	}

	if result.Content == "" {
		test.Error("Content should be populated")
	}

	if result.Score <= 0 {
		test.Error("Score should be positive")
	}
}

func Test_normalize_bm25_scores(test *testing.T) {
	results := []BM25Result{
		{ChunkID: "a", Score: 10.0},
		{ChunkID: "b", Score: 5.0},
		{ChunkID: "c", Score: 0.0},
	}

	normalized := normalize_bm25_scores(results)

	// "a" should have score 1.0 (max)
	if normalized["a"] != 1.0 {
		test.Errorf("expected a=1.0, got %f", normalized["a"])
	}

	// "c" should have score 0.0 (min)
	if normalized["c"] != 0.0 {
		test.Errorf("expected c=0.0, got %f", normalized["c"])
	}

	// "b" should have score 0.5 (middle)
	if normalized["b"] != 0.5 {
		test.Errorf("expected b=0.5, got %f", normalized["b"])
	}
}

func Test_normalize_bm25_scores_AllSame(test *testing.T) {
	results := []BM25Result{
		{ChunkID: "a", Score: 5.0},
		{ChunkID: "b", Score: 5.0},
		{ChunkID: "c", Score: 5.0},
	}

	normalized := normalize_bm25_scores(results)

	// All should be 0.5 when scores are identical
	for id, score := range normalized {
		if score != 0.5 {
			test.Errorf("expected %s=0.5, got %f", id, score)
		}
	}
}

func Test_normalize_bm25_scores_Empty(test *testing.T) {
	results := []BM25Result{}
	normalized := normalize_bm25_scores(results)

	if len(normalized) != 0 {
		test.Errorf("expected empty map, got %d entries", len(normalized))
	}
}

// Broad query detection tests

func Test_is_broad_query(test *testing.T) {
	tests := []struct {
		terms    []string
		expected bool
	}{
		{[]string{"routing"}, true},          // Single term = broad
		{[]string{"load", "function"}, true}, // Two terms = broad
		{[]string{"a", "b", "c"}, false},     // Three terms = not broad
		{[]string{}, true},                   // Empty = broad
	}

	for _, tc := range tests {
		result := is_broad_query(tc.terms)
		if result != tc.expected {
			test.Errorf("is_broad_query(%v) = %v, expected %v", tc.terms, result, tc.expected)
		}
	}
}

// Overview section detection tests

func Test_is_overview_section(test *testing.T) {
	tests := []struct {
		name        string
		chunk       *db.StoredChunk
		expected    bool
		description string
	}{
		{
			name: "introduction_heading",
			chunk: &db.StoredChunk{
				HeadingPath: []string{"Introduction"},
				Anchor:      "introduction",
			},
			expected:    true,
			description: "Should detect 'Introduction' heading",
		},
		{
			name: "getting_started_anchor",
			chunk: &db.StoredChunk{
				HeadingPath: []string{"Setup"},
				Anchor:      "getting-started",
			},
			expected:    true,
			description: "Should detect 'getting-started' anchor",
		},
		{
			name: "overview_in_path",
			chunk: &db.StoredChunk{
				HeadingPath: []string{"Routing Overview"},
				Anchor:      "routing-overview",
			},
			expected:    true,
			description: "Should detect 'Overview' in heading path",
		},
		{
			name: "what_is_heading",
			chunk: &db.StoredChunk{
				HeadingPath: []string{"What is SvelteKit?"},
				Anchor:      "what-is-sveltekit",
			},
			expected:    true,
			description: "Should detect 'What is' pattern",
		},
		{
			name: "first_section_top_level",
			chunk: &db.StoredChunk{
				HeadingPath: []string{"Routing"},
				Anchor:      "routing", // matches heading
			},
			expected:    true,
			description: "Should detect first/top-level section",
		},
		{
			name: "specific_subsection",
			chunk: &db.StoredChunk{
				HeadingPath: []string{"Routing", "Dynamic Parameters"},
				Anchor:      "dynamic-parameters",
			},
			expected:    false,
			description: "Specific subsection should not be overview",
		},
		{
			name: "further_reading",
			chunk: &db.StoredChunk{
				HeadingPath: []string{"Further Reading"},
				Anchor:      "further-reading",
			},
			expected:    false,
			description: "Further Reading is not an overview",
		},
	}

	for _, tc := range tests {
		test.Run(tc.name, func(t *testing.T) {
			result := is_overview_section(tc.chunk)
			if result != tc.expected {
				t.Errorf("%s: is_overview_section() = %v, expected %v",
					tc.description, result, tc.expected)
			}
		})
	}
}
