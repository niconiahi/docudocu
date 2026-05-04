package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/niconiahi/docudocu/internal/db"
	"github.com/niconiahi/docudocu/internal/embedding"
	"github.com/niconiahi/docudocu/internal/indexer"
	"github.com/niconiahi/docudocu/internal/search"
)

// Integration tests for: searching documentation
//
// Pipeline: query → embed → hybrid search (BM25 + vector) → dedupe → format
//
// Parent issue: DOC-8 (Step 3: Query Command)

func TestSearchDocumentation_FullPipeline(test *testing.T) {
	// Setup: create indexed documentation
	temp_dir := test.TempDir()
	os.Setenv("DOCUDOCU_DATA_DIR", temp_dir)
	defer os.Unsetenv("DOCUDOCU_DATA_DIR")

	target_id := "svelte"
	version := "5.0.0"

	// Create mock Ollama server
	server := create_mock_ollama_server(test)
	defer server.Close()

	// Create database with test chunks
	database, err := db.OpenMemory()
	if err != nil {
		test.Fatalf("Failed to open database: %v", err)
	}
	defer database.Close()

	// Create test chunks with varied content
	test_chunks := []indexer.Chunk{
		{
			ID:          "chunk1",
			TargetID:    target_id,
			Version:     version,
			FilePath:    "02-runes/01-state.md",
			HeadingPath: []string{"Runes", "$state"},
			Anchor:      "state",
			Content:     "The $state rune creates reactive state in Svelte 5. Use it to declare variables that update the DOM automatically.",
			ContentHash: "hash1",
			HasCode:     true,
			TokenCount:  25,
		},
		{
			ID:          "chunk2",
			TargetID:    target_id,
			Version:     version,
			FilePath:    "02-runes/02-derived.md",
			HeadingPath: []string{"Runes", "$derived"},
			Anchor:      "derived",
			Content:     "The $derived rune computes values from reactive state. It automatically updates when dependencies change.",
			ContentHash: "hash2",
			HasCode:     true,
			TokenCount:  20,
		},
		{
			ID:          "chunk3",
			TargetID:    target_id,
			Version:     version,
			FilePath:    "03-components/01-basics.md",
			HeadingPath: []string{"Components", "Basics"},
			Anchor:      "basics",
			Content:     "Components are the building blocks of Svelte applications. Each .svelte file is a component.",
			ContentHash: "hash3",
			HasCode:     false,
			TokenCount:  18,
		},
		{
			ID:          "chunk4",
			TargetID:    target_id,
			Version:     version,
			FilePath:    "04-events/01-handlers.md",
			HeadingPath: []string{"Events", "Handlers"},
			Anchor:      "handlers",
			Content:     "Use on:click, on:submit, and other event handlers to respond to user interactions.",
			ContentHash: "hash4",
			HasCode:     true,
			TokenCount:  15,
		},
	}

	// Save chunks to database
	if err := database.SaveChunks(test_chunks); err != nil {
		test.Fatalf("Failed to save chunks: %v", err)
	}

	// Create Ollama client
	ollama := embedding.NewOllamaClient(embedding.WithURL(server.URL))
	ctx := context.Background()

	// Generate embeddings for all chunks
	vector_index := search.NewVectorIndex()
	for _, chunk := range test_chunks {
		emb, err := ollama.Embed(ctx, chunk.Content)
		if err != nil {
			test.Fatalf("Failed to embed chunk: %v", err)
		}
		vector_index.Add(chunk.ID, emb)
	}

	// Build BM25 index
	bm25_index := search.NewBM25Index()
	for _, chunk := range test_chunks {
		bm25_index.Add(chunk.ID, chunk.Content)
	}

	// Create hybrid searcher
	searcher := search.NewHybridSearcher(bm25_index, vector_index, database)

	// Test 1: Search for "$state"
	query := "$state reactive"
	query_embedding, err := ollama.Embed(ctx, query)
	if err != nil {
		test.Fatalf("Failed to embed query: %v", err)
	}

	results, err := searcher.Search(query, query_embedding, 5, 0.5)
	if err != nil {
		test.Fatalf("Search failed: %v", err)
	}

	if len(results) == 0 {
		test.Error("Expected search results for '$state reactive'")
	}

	// Verify top result contains $state content
	found_state := false
	for _, result := range results {
		if strings.Contains(result.Content, "$state") {
			found_state = true
			break
		}
	}
	if !found_state {
		test.Error("Expected to find $state in results")
	}

	test.Logf("Search for '%s' returned %d results", query, len(results))
}

func TestSearchDocumentation_HybridCombinesResults(test *testing.T) {
	// Test that hybrid search combines BM25 and vector results

	database, _ := db.OpenMemory()
	defer database.Close()

	server := create_mock_ollama_server(test)
	defer server.Close()

	// Create chunks: one with exact keyword, one semantically similar
	chunks := []indexer.Chunk{
		{
			ID:          "exact_match",
			TargetID:    "svelte",
			Version:     "5.0.0",
			FilePath:    "exact.md",
			HeadingPath: []string{"Exact"},
			Content:     "This document mentions $state $state $state many times for BM25.",
			ContentHash: "h1",
			TokenCount:  15,
		},
		{
			ID:          "semantic_match",
			TargetID:    "svelte",
			Version:     "5.0.0",
			FilePath:    "semantic.md",
			HeadingPath: []string{"Semantic"},
			Content:     "Reactive variables are automatically tracked and update the UI.",
			ContentHash: "h2",
			TokenCount:  12,
		},
	}

	database.SaveChunks(chunks)

	// Build indexes
	bm25_index := search.NewBM25Index()
	for _, c := range chunks {
		bm25_index.Add(c.ID, c.Content)
	}

	// For vector, give semantic_match higher similarity to the query concept
	vector_index := search.NewVectorIndex()
	vector_index.Add("exact_match", []float32{0.1, 0.0, 0.0, 0.0})
	vector_index.Add("semantic_match", []float32{0.9, 0.0, 0.0, 0.0})

	searcher := search.NewHybridSearcher(bm25_index, vector_index, database)

	// Query embedding similar to semantic_match
	query_embedding := []float32{0.85, 0.0, 0.0, 0.0}

	// With alpha=0.5, both should appear (BM25 favors exact_match, vector favors semantic_match)
	results, _ := searcher.Search("$state", query_embedding, 2, 0.5)

	if len(results) != 2 {
		test.Errorf("Expected 2 results from hybrid search, got %d", len(results))
	}

	// Both chunks should be in results
	ids := make(map[string]bool)
	for _, r := range results {
		ids[r.ChunkID] = true
	}

	if !ids["exact_match"] || !ids["semantic_match"] {
		test.Error("Expected both exact_match and semantic_match in hybrid results")
	}
}

func TestSearchDocumentation_Deduplication(test *testing.T) {
	// Verify same chunk appearing in both BM25 and vector is deduplicated

	database, _ := db.OpenMemory()
	defer database.Close()

	chunk := indexer.Chunk{
		ID:          "unique_chunk",
		TargetID:    "svelte",
		Version:     "5.0.0",
		FilePath:    "test.md",
		HeadingPath: []string{"Test"},
		Content:     "$state rune for reactive state management in Svelte 5 applications with proper typing",
		ContentHash: "hash",
		TokenCount:  10,
	}

	database.SaveChunk(&chunk)

	bm25_index := search.NewBM25Index()
	bm25_index.Add(chunk.ID, chunk.Content)

	vector_index := search.NewVectorIndex()
	vector_index.Add(chunk.ID, []float32{0.5, 0.5, 0.5, 0.5})

	searcher := search.NewHybridSearcher(bm25_index, vector_index, database)

	results, _ := searcher.Search("$state", []float32{0.5, 0.5, 0.5, 0.5}, 10, 0.5)

	// Should only appear once despite being in both indexes
	if len(results) != 1 {
		test.Errorf("Expected 1 deduplicated result, got %d", len(results))
	}

	if results[0].ChunkID != "unique_chunk" {
		test.Errorf("Expected unique_chunk, got %s", results[0].ChunkID)
	}
}

func TestSearchDocumentation_DevTokensFound(test *testing.T) {
	// Verify dev-specific tokens can be searched

	database, _ := db.OpenMemory()
	defer database.Close()

	chunks := []indexer.Chunk{
		{
			ID:          "c1",
			TargetID:    "svelte",
			Version:     "5.0.0",
			FilePath:    "runes.md",
			Content:     "Use $state and $derived for reactivity in your Svelte 5 components and applications",
			ContentHash: "h1",
		},
		{
			ID:          "c2",
			TargetID:    "svelte",
			Version:     "5.0.0",
			FilePath:    "files.md",
			Content:     "Create +page.svelte and +layout.server.ts files for your SvelteKit application routing",
			ContentHash: "h2",
		},
		{
			ID:          "c3",
			TargetID:    "svelte",
			Version:     "5.0.0",
			FilePath:    "events.md",
			Content:     "Use on:click and bind:value for interactions with DOM elements in your components",
			ContentHash: "h3",
		},
	}

	database.SaveChunks(chunks)

	bm25_index := search.NewBM25Index()
	for _, c := range chunks {
		bm25_index.Add(c.ID, c.Content)
	}

	// Just test BM25 (no vectors needed for dev token test)
	vector_index := search.NewVectorIndex()
	for _, c := range chunks {
		vector_index.Add(c.ID, []float32{0.1, 0.1, 0.1, 0.1})
	}

	searcher := search.NewHybridSearcher(bm25_index, vector_index, database)
	dummy_embedding := []float32{0.1, 0.1, 0.1, 0.1}

	dev_tokens := []struct {
		token    string
		expected string
	}{
		{"$state", "c1"},
		{"$derived", "c1"},
		{"+page.svelte", "c2"},
		{"+layout.server.ts", "c2"},
		{"on:click", "c3"},
		{"bind:value", "c3"},
	}

	for _, tc := range dev_tokens {
		results, _ := searcher.Search(tc.token, dummy_embedding, 1, 0.0) // alpha=0 for pure BM25
		if len(results) == 0 {
			test.Errorf("Dev token %q not found", tc.token)
			continue
		}
		if results[0].ChunkID != tc.expected {
			test.Errorf("Dev token %q: expected chunk %s, got %s", tc.token, tc.expected, results[0].ChunkID)
		}
	}
}

func TestSearchDocumentation_FormatterOutput(test *testing.T) {
	// Test that search results are properly formatted

	results := []search.SearchResult{
		{
			ChunkID:     "c1",
			Score:       0.85,
			FilePath:    "docs/svelte/runes.md",
			HeadingPath: []string{"Svelte", "Runes", "$state"},
			Anchor:      "state",
			Content:     "The $state rune creates reactive state.",
			HasCode:     true,
			TokenCount:  10,
		},
	}

	// Test CLI format
	cli_output := search.FormatForCLI(results, false)
	if !strings.Contains(cli_output, "Svelte > Runes > $state") {
		test.Error("CLI output should contain heading path")
	}
	if !strings.Contains(cli_output, "Score: 0.850") {
		test.Error("CLI output should contain score")
	}

	// Test JSON format
	json_output, err := search.FormatAsJSON(results, "test query", "svelte")
	if err != nil {
		test.Fatalf("FormatAsJSON failed: %v", err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal([]byte(json_output), &parsed); err != nil {
		test.Fatalf("Invalid JSON output: %v", err)
	}

	if parsed["query"] != "test query" {
		test.Error("JSON should contain query")
	}
	if parsed["source"] != "svelte" {
		test.Error("JSON should contain source")
	}

	// Test LLM context format
	config := search.DefaultFormatConfig()
	formatted := search.FormatContext(results, "test query", "svelte", config)

	if formatted.ResultCount != 1 {
		test.Errorf("Expected 1 result, got %d", formatted.ResultCount)
	}
	if !strings.Contains(formatted.Context, "Source: docs/svelte/runes.md#state") {
		test.Error("Context should contain citation")
	}
}

func TestSearchDocumentation_EmptyResults(test *testing.T) {
	// Test handling of no results

	database, _ := db.OpenMemory()
	defer database.Close()

	bm25_index := search.NewBM25Index()
	vector_index := search.NewVectorIndex()

	searcher := search.NewHybridSearcher(bm25_index, vector_index, database)

	results, err := searcher.Search("nonexistent", []float32{0.1, 0.1, 0.1, 0.1}, 5, 0.5)
	if err != nil {
		test.Fatalf("Search should not error on empty results: %v", err)
	}

	if len(results) != 0 {
		test.Errorf("Expected 0 results, got %d", len(results))
	}

	// Formatter should handle empty gracefully
	cli_output := search.FormatForCLI(results, false)
	if !strings.Contains(cli_output, "No results found") {
		test.Error("CLI should show 'no results' message")
	}
}

func TestSearchDocumentation_TopKRespected(test *testing.T) {
	// Verify top_k limit is respected

	database, _ := db.OpenMemory()
	defer database.Close()

	// Create more chunks than top_k with distinct content
	var chunks []indexer.Chunk
	contents := []string{
		"$state is great for reactive apps and provides fine-grained reactivity in Svelte 5",
		"$state allows you to declare reactive variables that automatically track dependencies",
		"$state rune creates a reactive variable that updates the UI when its value changes",
		"Using $state in your components enables automatic reactivity without boilerplate",
		"The $state rune is the foundation of Svelte 5's reactivity system for components",
		"Declare state with $state to get reactive updates in your Svelte application",
		"$state provides a simpler mental model for reactivity compared to Svelte 4 stores",
		"Combine $state with $derived to create computed values that update automatically",
		"The $state rune makes it easy to build interactive user interfaces with Svelte 5",
		"Learn how $state works to build powerful reactive applications with Svelte framework",
	}
	for i := 0; i < 10; i++ {
		chunks = append(chunks, indexer.Chunk{
			ID:          string(rune('a' + i)),
			TargetID:    "svelte",
			Version:     "5.0.0",
			FilePath:    fmt.Sprintf("test%d.md", i),
			Content:     contents[i],
			ContentHash: string(rune('h' + i)),
		})
	}
	database.SaveChunks(chunks)

	bm25_index := search.NewBM25Index()
	vector_index := search.NewVectorIndex()
	for _, c := range chunks {
		bm25_index.Add(c.ID, c.Content)
		vector_index.Add(c.ID, []float32{0.5, 0.5, 0.5, 0.5})
	}

	searcher := search.NewHybridSearcher(bm25_index, vector_index, database)

	// Request top_k=3
	results, _ := searcher.Search("$state", []float32{0.5, 0.5, 0.5, 0.5}, 3, 0.5)

	if len(results) != 3 {
		test.Errorf("Expected 3 results (top_k=3), got %d", len(results))
	}
}

// Helper: create mock Ollama server for testing
func create_mock_ollama_server(test *testing.T) *httptest.Server {
	test.Helper()

	call_count := 0
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			json.NewEncoder(w).Encode(map[string]interface{}{
				"models": []map[string]string{
					{"name": "gte-Qwen2-1.5B-instruct:latest"},
				},
			})
		case "/api/embeddings":
			call_count++
			// Generate unique embeddings based on call count
			emb := make([]float32, 1536)
			for i := range emb {
				emb[i] = float32(call_count) * 0.001 * float32(i%100)
			}
			json.NewEncoder(w).Encode(map[string]interface{}{
				"embedding": emb,
			})
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
}
