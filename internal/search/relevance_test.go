package search

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/niconiahi/docudocu/internal/db"
	"github.com/niconiahi/docudocu/internal/embedding"
	"github.com/niconiahi/docudocu/internal/storage"
)

// RelevanceTestCase defines a golden test case for search quality
type RelevanceTestCase struct {
	Query           string
	Target          string   // e.g., "svelte-kit" or "svelte"
	ExpectedTopFile string   // file path that should rank #1
	ExpectedInTop3  []string // files that MUST appear in top 3
}

// Golden test cases for search quality
// These represent real user queries and expected results
var RELEVANCE_TEST_CASES = []RelevanceTestCase{
	// SvelteKit routing
	{
		Query:           "page.server load function",
		Target:          "svelte-kit",
		ExpectedTopFile: "20-core-concepts/10-routing.md",
		ExpectedInTop3:  []string{"20-core-concepts/10-routing.md"},
	},
	{
		Query:           "+page.server.js",
		Target:          "svelte-kit",
		ExpectedTopFile: "20-core-concepts/10-routing.md",
	},
	// SvelteKit form actions
	{
		Query:           "form actions SvelteKit",
		Target:          "svelte-kit",
		ExpectedTopFile: "20-core-concepts/30-form-actions.md",
	},
	{
		Query:           "actions default export",
		Target:          "svelte-kit",
		ExpectedTopFile: "20-core-concepts/30-form-actions.md",
	},
	// Svelte runes
	{
		Query:           "$state reactive",
		Target:          "svelte",
		ExpectedTopFile: "02-runes/02-$state.md",
	},
	{
		Query:           "$derived computed",
		Target:          "svelte",
		ExpectedTopFile: "02-runes/03-$derived.md",
	},
	{
		Query:           "$effect side effects",
		Target:          "svelte",
		ExpectedTopFile: "02-runes/04-$effect.md",
	},
	// SvelteKit hooks
	{
		Query:           "hooks server handle",
		Target:          "svelte-kit",
		ExpectedTopFile: "30-advanced/20-hooks.md",
	},
	// SvelteKit load
	{
		Query:           "load function data fetching",
		Target:          "svelte-kit",
		ExpectedTopFile: "20-core-concepts/20-load.md",
	},
}

// RelevanceMetrics holds computed metrics for a test run
type RelevanceMetrics struct {
	MRR        float64 // Mean Reciprocal Rank
	HitAt1     float64 // % of queries where expected file was #1
	HitAt3     float64 // % of queries where expected file was in top 3
	TotalCases int
}

func TestRelevance_Baseline(test *testing.T) {
	metrics := run_relevance_tests(test, 0.5) // current alpha

	test.Logf("=== Relevance Metrics (alpha=0.5) ===")
	test.Logf("MRR:      %.3f", metrics.MRR)
	test.Logf("Hit@1:    %.1f%%", metrics.HitAt1*100)
	test.Logf("Hit@3:    %.1f%%", metrics.HitAt3*100)
	test.Logf("Cases:    %d", metrics.TotalCases)
}

func TestRelevance_AlphaTuning(test *testing.T) {
	alphas := []float64{0.3, 0.4, 0.5, 0.6, 0.7}

	test.Logf("=== Alpha Tuning Results ===")
	test.Logf("%-6s  %-6s  %-6s  %-6s", "Alpha", "MRR", "Hit@1", "Hit@3")
	test.Logf("%-6s  %-6s  %-6s  %-6s", "-----", "-----", "-----", "-----")

	var best_alpha float64
	var best_mrr float64

	for _, alpha := range alphas {
		metrics := run_relevance_tests(test, alpha)
		test.Logf("%-6.1f  %-6.3f  %-5.1f%%  %-5.1f%%",
			alpha, metrics.MRR, metrics.HitAt1*100, metrics.HitAt3*100)

		if metrics.MRR > best_mrr {
			best_mrr = metrics.MRR
			best_alpha = alpha
		}
	}

	test.Logf("")
	test.Logf("Best alpha: %.1f (MRR: %.3f)", best_alpha, best_mrr)
}

func run_relevance_tests(test *testing.T, alpha float64) RelevanceMetrics {
	test.Helper()

	// Check if indexes exist
	svelte_kit_index := storage.IndexDir("svelte-kit")
	svelte_index := storage.IndexDir("svelte")

	if !index_exists(svelte_kit_index) && !index_exists(svelte_index) {
		test.Skip("Skipping relevance tests: no indexes found. Run 'docudocu sync' first.")
	}

	// Open database
	database, error := db.Open()
	if error != nil {
		test.Fatalf("Failed to open database: %v", error)
	}
	defer database.Close()

	// Check Ollama
	ollama := embedding.NewOllamaClient()
	if error := ollama.Ping(context.Background()); error != nil {
		test.Skip("Skipping relevance tests: Ollama not running")
	}

	// Load indexes per target
	indexes := make(map[string]*HybridSearcher)

	if index_exists(svelte_kit_index) {
		searcher, error := load_searcher("svelte-kit", database)
		if error != nil {
			test.Fatalf("Failed to load svelte-kit index: %v", error)
		}
		indexes["svelte-kit"] = searcher
	}

	if index_exists(svelte_index) {
		searcher, error := load_searcher("svelte", database)
		if error != nil {
			test.Fatalf("Failed to load svelte index: %v", error)
		}
		indexes["svelte"] = searcher
	}

	// Run tests
	var total_rr float64
	var hit_at_1 int
	var hit_at_3 int
	var total_cases int

	for _, tc := range RELEVANCE_TEST_CASES {
		searcher, exists := indexes[tc.Target]
		if !exists {
			continue // Skip if target not indexed
		}

		// Embed query
		query_embedding, error := ollama.Embed(context.Background(), tc.Query)
		if error != nil {
			test.Logf("Failed to embed query %q: %v", tc.Query, error)
			continue
		}

		// Search
		results, error := searcher.Search(tc.Query, query_embedding, 10, alpha)
		if error != nil {
			test.Logf("Search failed for %q: %v", tc.Query, error)
			continue
		}

		// Find position of expected file
		position := find_file_position(results, tc.ExpectedTopFile)

		total_cases++

		if position > 0 {
			total_rr += 1.0 / float64(position)

			if position == 1 {
				hit_at_1++
			}
			if position <= 3 {
				hit_at_3++
			}
		}

		// Log individual result for debugging
		if position != 1 {
			test.Logf("  MISS: %q → expected %s at #1, got #%d",
				tc.Query, tc.ExpectedTopFile, position)
			if len(results) > 0 {
				test.Logf("        actual #1: %s (score: %.3f)",
					results[0].FilePath, results[0].Score)
			}
		}
	}

	if total_cases == 0 {
		return RelevanceMetrics{}
	}

	return RelevanceMetrics{
		MRR:        total_rr / float64(total_cases),
		HitAt1:     float64(hit_at_1) / float64(total_cases),
		HitAt3:     float64(hit_at_3) / float64(total_cases),
		TotalCases: total_cases,
	}
}

func index_exists(index_dir string) bool {
	vector_path := filepath.Join(index_dir, "vectors.gob")
	_, error := os.Stat(vector_path)
	return error == nil
}

func load_searcher(target_id string, database *db.Database) (*HybridSearcher, error) {
	index_dir := storage.IndexDir(target_id)

	vector_index := NewVectorIndex()
	if error := vector_index.Load(filepath.Join(index_dir, "vectors.gob")); error != nil {
		return nil, error
	}

	bm25_index := NewBM25Index()
	if error := bm25_index.Load(filepath.Join(index_dir, "bm25.gob")); error != nil {
		return nil, error
	}

	return NewHybridSearcher(bm25_index, vector_index, database), nil
}

func find_file_position(results []SearchResult, expected_file string) int {
	for i, result := range results {
		// Match if result file path contains expected file
		if filepath.Base(result.FilePath) == filepath.Base(expected_file) {
			return i + 1 // 1-indexed
		}
		// Also try full path match
		if result.FilePath == expected_file {
			return i + 1
		}
		// Partial match for nested paths
		if len(result.FilePath) >= len(expected_file) &&
			result.FilePath[len(result.FilePath)-len(expected_file):] == expected_file {
			return i + 1
		}
	}
	return 0 // Not found
}
