package integration

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/niconiahi/docudocu/internal/db"
	"github.com/niconiahi/docudocu/internal/embedding"
	"github.com/niconiahi/docudocu/internal/search"
	"github.com/niconiahi/docudocu/internal/storage"
)

// Integration tests for: comparing score gap thresholds
//
// Purpose: Find the optimal SCORE_GAP_THRESHOLD that cuts off results
// after a significant score drop (cliff detection).
//
// Run with: mage test:integration TestGap

func TestGap_Threshold_StoreQuery(test *testing.T) {
	searcher, ollama := setup_gap_test(test)

	query := "store"
	query_embedding, error := ollama.Embed(context.Background(), query)
	if error != nil {
		test.Fatalf("Failed to embed query: %v", error)
	}

	results, error := searcher.Search(query, query_embedding, 15, 0.5)
	if error != nil {
		test.Fatalf("Search failed: %v", error)
	}

	test.Logf("=== Gap Threshold Comparison for '%s' ===", query)
	test.Logf("")
	test.Logf("Raw results (%d total):", len(results))
	for i, result := range results {
		drop := ""
		if i > 0 {
			drop_pct := (1 - result.Score/results[i-1].Score) * 100
			drop = fmt.Sprintf(" (%.0f%% drop)", drop_pct)
		}
		test.Logf("  %2d. %.3f  %s%s", i+1, result.Score, result.Anchor, drop)
	}
	test.Logf("")

	// Test different gap thresholds (current is 0.40)
	gaps := []float64{0.40, 0.50, 0.60, 0.65, 0.70, 0.75, 0.80}

	test.Logf("Gap threshold = ratio below which we cut (e.g., 0.70 cuts if score < prev*0.70)")
	test.Logf("")
	test.Logf("%-10s  %-6s  %s", "Gap", "Kept", "Anchors")
	test.Logf("%-10s  %-6s  %s", "---", "----", "-------")

	for _, gap := range gaps {
		filtered := filter_by_gap(results, gap)
		anchors := extract_gap_anchors(filtered)
		test.Logf("%.2f       %-6d  %v", gap, len(filtered), anchors)
	}
}

func TestGap_Threshold_RunesQuery(test *testing.T) {
	searcher, ollama := setup_gap_test(test)

	query := "$state $derived runes"
	query_embedding, error := ollama.Embed(context.Background(), query)
	if error != nil {
		test.Fatalf("Failed to embed query: %v", error)
	}

	results, error := searcher.Search(query, query_embedding, 15, 0.5)
	if error != nil {
		test.Fatalf("Search failed: %v", error)
	}

	test.Logf("=== Gap Threshold Comparison for '%s' ===", query)
	test.Logf("")
	test.Logf("Raw results (%d total):", len(results))
	for i, result := range results {
		drop := ""
		if i > 0 {
			drop_pct := (1 - result.Score/results[i-1].Score) * 100
			drop = fmt.Sprintf(" (%.0f%% drop)", drop_pct)
		}
		test.Logf("  %2d. %.3f  %s%s", i+1, result.Score, result.Anchor, drop)
	}
	test.Logf("")

	gaps := []float64{0.40, 0.50, 0.60, 0.65, 0.70, 0.75, 0.80}

	test.Logf("%-10s  %-6s  %s", "Gap", "Kept", "Anchors")
	test.Logf("%-10s  %-6s  %s", "---", "----", "-------")

	for _, gap := range gaps {
		filtered := filter_by_gap(results, gap)
		anchors := extract_gap_anchors(filtered)
		test.Logf("%.2f       %-6d  %v", gap, len(filtered), anchors)
	}
}

func setup_gap_test(test *testing.T) (*search.HybridSearcher, *embedding.OllamaClient) {
	test.Helper()

	svelte_index := storage.IndexDir("svelte")
	svelte_kit_index := storage.IndexDir("svelte-kit")

	if !gap_file_exists(filepath.Join(svelte_index, "vectors.gob")) &&
		!gap_file_exists(filepath.Join(svelte_kit_index, "vectors.gob")) {
		test.Skip("Skipping: no indexes found. Run 'docudocu sync' first.")
	}

	ollama := embedding.NewOllamaClient()
	if error := ollama.Ping(context.Background()); error != nil {
		test.Skip("Skipping: Ollama not running")
	}

	database, error := db.Open()
	if error != nil {
		test.Fatalf("Failed to open database: %v", error)
	}
	test.Cleanup(func() { database.Close() })

	var searcher *search.HybridSearcher

	if gap_file_exists(filepath.Join(svelte_kit_index, "vectors.gob")) {
		searcher = load_gap_index(test, "svelte-kit", database)
	} else {
		searcher = load_gap_index(test, "svelte", database)
	}

	return searcher, ollama
}

func load_gap_index(test *testing.T, target_id string, database *db.Database) *search.HybridSearcher {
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

func filter_by_gap(results []search.SearchResult, gap_threshold float64) []search.SearchResult {
	if len(results) == 0 {
		return results
	}

	filtered := make([]search.SearchResult, 0)

	for i, result := range results {
		// Gap detection - cut if score drops below threshold ratio of previous
		if i > 0 {
			previous_score := filtered[len(filtered)-1].Score
			if result.Score < previous_score*gap_threshold {
				break
			}
		}

		filtered = append(filtered, result)
	}

	return filtered
}

func extract_gap_anchors(results []search.SearchResult) []string {
	anchors := make([]string, len(results))
	for i, r := range results {
		anchors[i] = r.Anchor
	}
	return anchors
}

func gap_file_exists(path string) bool {
	info, error := filepath.Glob(path)
	return error == nil && len(info) > 0
}
