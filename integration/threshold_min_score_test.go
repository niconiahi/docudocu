package integration

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/niconiahi/docudocu/internal/db"
	"github.com/niconiahi/docudocu/internal/embedding"
	"github.com/niconiahi/docudocu/internal/search"
	"github.com/niconiahi/docudocu/internal/storage"
)

// Integration tests for: comparing minimum score thresholds
//
// Purpose: Find the optimal MIN_RESULT_SCORE that filters tangential results
// while keeping relevant ones.
//
// Run with: mage test:integration TestThreshold

func TestThreshold_MinScore_StoreQuery(test *testing.T) {
	searcher, ollama := setup_threshold_test(test)

	query := "store"
	query_embedding, error := ollama.Embed(context.Background(), query)
	if error != nil {
		test.Fatalf("Failed to embed query: %v", error)
	}

	// Get raw results (high top_k to see all candidates)
	results, error := searcher.Search(query, query_embedding, 15, 0.5)
	if error != nil {
		test.Fatalf("Search failed: %v", error)
	}

	test.Logf("=== Min Score Threshold Comparison for '%s' ===", query)
	test.Logf("")
	test.Logf("Raw results (%d total):", len(results))
	for i, result := range results {
		test.Logf("  %2d. %.3f  %.2f conf  %s", i+1, result.Score, result.Confidence, result.Anchor)
	}
	test.Logf("")

	// Test different thresholds
	thresholds := []float64{0.15, 0.20, 0.25, 0.30, 0.35, 0.40, 0.45, 0.50}

	test.Logf("%-10s  %-6s  %s", "Threshold", "Kept", "Anchors")
	test.Logf("%-10s  %-6s  %s", "---------", "----", "-------")

	for _, threshold := range thresholds {
		filtered := filter_by_min_score(results, threshold)
		anchors := extract_anchors(filtered)
		test.Logf("%.2f       %-6d  %v", threshold, len(filtered), anchors)
	}
}

// TestFilterByQuality_StoreQuery tests what the MCP tool would actually return
// using the real FilterByQuality function with current settings.
func TestFilterByQuality_StoreQuery(test *testing.T) {
	searcher, ollama := setup_threshold_test(test)

	query := "store"
	query_embedding, error := ollama.Embed(context.Background(), query)
	if error != nil {
		test.Fatalf("Failed to embed query: %v", error)
	}

	// Get raw results
	results, error := searcher.Search(query, query_embedding, 15, 0.5)
	if error != nil {
		test.Fatalf("Search failed: %v", error)
	}

	test.Logf("=== FilterByQuality Output for '%s' (what MCP tool returns) ===", query)
	test.Logf("")
	test.Logf("Raw results: %d", len(results))

	// Apply the actual FilterByQuality function (same as MCP tool)
	filtered := search.FilterByQuality(results)

	test.Logf("After FilterByQuality: %d", len(filtered))
	test.Logf("")
	test.Logf("Final results:")
	for i, result := range filtered {
		test.Logf("  %2d. %.3f  %.2f conf  %s", i+1, result.Score, result.Confidence, result.Anchor)
	}

	// Check if hydration is in the results (it shouldn't be with topic relevance)
	has_hydration := false
	for _, r := range filtered {
		if r.Anchor == "hydration" {
			has_hydration = true
			break
		}
	}

	if has_hydration {
		test.Errorf("FAIL: 'hydration' should be filtered out for 'store' query")
	} else {
		test.Logf("")
		test.Logf("PASS: 'hydration' correctly filtered out")
	}
}

func TestThreshold_MinScore_RunesQuery(test *testing.T) {
	searcher, ollama := setup_threshold_test(test)

	query := "$state $derived runes"
	query_embedding, error := ollama.Embed(context.Background(), query)
	if error != nil {
		test.Fatalf("Failed to embed query: %v", error)
	}

	results, error := searcher.Search(query, query_embedding, 15, 0.5)
	if error != nil {
		test.Fatalf("Search failed: %v", error)
	}

	test.Logf("=== Min Score Threshold Comparison for '%s' ===", query)
	test.Logf("")
	test.Logf("Raw results (%d total):", len(results))
	for i, result := range results {
		test.Logf("  %2d. %.3f  %.2f conf  %s", i+1, result.Score, result.Confidence, result.Anchor)
	}
	test.Logf("")

	thresholds := []float64{0.15, 0.20, 0.25, 0.30, 0.35, 0.40, 0.45, 0.50}

	test.Logf("%-10s  %-6s  %s", "Threshold", "Kept", "Anchors")
	test.Logf("%-10s  %-6s  %s", "---------", "----", "-------")

	for _, threshold := range thresholds {
		filtered := filter_by_min_score(results, threshold)
		anchors := extract_anchors(filtered)
		test.Logf("%.2f       %-6d  %v", threshold, len(filtered), anchors)
	}
}

// setup_threshold_test loads real indexes for testing
func setup_threshold_test(test *testing.T) (*search.HybridSearcher, *embedding.OllamaClient) {
	test.Helper()

	// Check for real indexes
	svelte_index := storage.IndexDir("svelte")
	svelte_kit_index := storage.IndexDir("svelte-kit")

	if !file_exists(filepath.Join(svelte_index, "vectors.gob")) &&
		!file_exists(filepath.Join(svelte_kit_index, "vectors.gob")) {
		test.Skip("Skipping: no indexes found. Run 'docudocu sync' first.")
	}

	// Check Ollama
	ollama := embedding.NewOllamaClient()
	if error := ollama.Ping(context.Background()); error != nil {
		test.Skip("Skipping: Ollama not running")
	}

	// Open database
	database, error := db.Open()
	if error != nil {
		test.Fatalf("Failed to open database: %v", error)
	}
	test.Cleanup(func() { database.Close() })

	// Load indexes (prefer svelte-kit for store queries)
	var searcher *search.HybridSearcher

	if file_exists(filepath.Join(svelte_kit_index, "vectors.gob")) {
		searcher = load_index(test, "svelte-kit", database)
	} else {
		searcher = load_index(test, "svelte", database)
	}

	return searcher, ollama
}

func load_index(test *testing.T, target_id string, database *db.Database) *search.HybridSearcher {
	test.Helper()

	index_dir := storage.IndexDir(target_id)

	vector_index := search.NewVectorIndex()
	if error := vector_index.Load(filepath.Join(index_dir, "vectors.gob")); error != nil {
		test.Fatalf("Failed to load vector index: %v", error)
	}

	bm25_index := search.NewBM25Index()
	if error := bm25_index.Load(filepath.Join(index_dir, "bm25.gob")); error != nil {
		test.Fatalf("Failed to load BM25 index: %v", error)
	}

	return search.NewHybridSearcher(bm25_index, vector_index, database)
}

func filter_by_min_score(results []search.SearchResult, min_score float64) []search.SearchResult {
	filtered := make([]search.SearchResult, 0)
	for _, result := range results {
		if result.Score >= min_score {
			filtered = append(filtered, result)
		}
	}
	return filtered
}

func extract_anchors(results []search.SearchResult) []string {
	anchors := make([]string, len(results))
	for i, r := range results {
		anchors[i] = r.Anchor
	}
	return anchors
}

func file_exists(path string) bool {
	info, error := filepath.Glob(path)
	return error == nil && len(info) > 0
}
