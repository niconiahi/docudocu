package commands

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/niconiahi/docudocu/internal/db"
	"github.com/niconiahi/docudocu/internal/embedding"
	"github.com/niconiahi/docudocu/internal/license"
	"github.com/niconiahi/docudocu/internal/search"
	"github.com/niconiahi/docudocu/internal/storage"
	"github.com/niconiahi/docudocu/internal/targets"
)

const (
	DEFAULT_TOP_K = 5
	DEFAULT_ALPHA = 0.5 // Equal weight between BM25 and vector
)

func Query(args []string) {
	if error := license.RequireLicense(); error != nil {
		fmt.Fprintln(os.Stderr, error)
		os.Exit(1)
	}

	// Parse arguments
	raw := false
	top_k := DEFAULT_TOP_K
	var target_arg string
	var query_parts []string

	for i := 0; i < len(args); i++ {
		arg := args[i]

		if arg == "--raw" || arg == "-r" {
			raw = true
		} else if arg == "--top-k" || arg == "-k" {
			if i+1 < len(args) {
				i++
				if n, error := strconv.Atoi(args[i]); error == nil && n > 0 {
					top_k = n
				}
			}
		} else if strings.HasPrefix(arg, "--top-k=") {
			if n, error := strconv.Atoi(strings.TrimPrefix(arg, "--top-k=")); error == nil && n > 0 {
				top_k = n
			}
		} else if strings.HasPrefix(arg, "-k=") {
			if n, error := strconv.Atoi(strings.TrimPrefix(arg, "-k=")); error == nil && n > 0 {
				top_k = n
			}
		} else if !strings.HasPrefix(arg, "-") {
			if target_arg == "" {
				target_arg = arg
			} else {
				query_parts = append(query_parts, arg)
			}
		}
	}

	query := strings.Join(query_parts, " ")

	if target_arg == "" || query == "" {
		fmt.Fprintln(os.Stderr, "Usage: docudocu query <target@version> <query>")
		fmt.Fprintln(os.Stderr, "Examples:")
		fmt.Fprintln(os.Stderr, "  docudocu query svelte@5.48.5 \"how to use \\$state\"")
		fmt.Fprintln(os.Stderr, "  docudocu query svelte@5.48.5 \"hooks\" --top-k 10")
		fmt.Fprintln(os.Stderr, "  docudocu query svelte@5.48.5 \"hooks\" --raw")
		os.Exit(1)
	}

	target_id, version_number, error := targets.ParseTargetVersion(target_arg)
	if error != nil {
		fmt.Fprintln(os.Stderr, error)
		os.Exit(1)
	}

	target, error := targets.Get(target_id)
	if error != nil {
		fmt.Fprintf(os.Stderr, "Unknown target: %s\n", target_id)
		os.Exit(1)
	}

	error = run_query(target, version_number, query, top_k, raw)
	if error != nil {
		fmt.Fprintf(os.Stderr, "Query failed: %v\n", error)
		os.Exit(1)
	}
}

func run_query(target targets.Target, version_number string, query string, top_k int, raw bool) error {
	start := time.Now()

	// 1. Check index exists
	index_dir := storage.IndexDir(target.ID)
	vector_path := filepath.Join(index_dir, "vectors.gob")
	bm25_path := filepath.Join(index_dir, "bm25.gob")

	if _, error := os.Stat(vector_path); os.IsNotExist(error) {
		return fmt.Errorf("no index found for %s. Run 'docudocu index %s' first", target.ID, target.ID)
	}

	// 2. Check Ollama is running
	ctx := context.Background()
	ollama := embedding.NewOllamaClient()

	if error := ollama.Ping(ctx); error != nil {
		return fmt.Errorf("Ollama is not running. Please start Ollama:\n  ollama serve")
	}

	// 3. Open database
	database, error := db.Open()
	if error != nil {
		return fmt.Errorf("failed to open database: %w", error)
	}
	defer database.Close()

	// 4. Load indexes
	vector_index := search.NewVectorIndex()
	if error := vector_index.Load(vector_path); error != nil {
		return fmt.Errorf("failed to load vector index: %w", error)
	}

	bm25_index := search.NewBM25Index()
	if error := bm25_index.Load(bm25_path); error != nil {
		return fmt.Errorf("failed to load BM25 index: %w", error)
	}

	// 5. Preprocess query to correct typos before embedding
	// BM25 handles typos via its own fuzzy matching, but vector search needs corrected terms
	corrected_query := search.PreprocessQuery(query)

	// 6. Embed the corrected query for vector search
	query_embedding, error := ollama.Embed(ctx, corrected_query)
	if error != nil {
		return fmt.Errorf("failed to embed query: %w", error)
	}

	// 7. Run hybrid search (BM25 uses original query with fuzzy matching)
	searcher := search.NewHybridSearcher(bm25_index, vector_index, database)
	results, error := searcher.Search(query, query_embedding, top_k, DEFAULT_ALPHA)
	if error != nil {
		return fmt.Errorf("search failed: %w", error)
	}

	elapsed := time.Since(start)

	// 7. Format and output results
	if raw {
		// JSON output
		json_output, error := search.FormatAsJSON(results, query, target.ID)
		if error != nil {
			return fmt.Errorf("failed to format JSON: %w", error)
		}
		fmt.Println(json_output)
	} else {
		// Human-readable output
		if len(results) == 0 {
			fmt.Printf("No results found for \"%s\" in %s.\n", query, target.ID)
			return nil
		}

		fmt.Printf("Found %d results for \"%s\" in %.2fs\n\n", len(results), query, elapsed.Seconds())
		fmt.Println(strings.Repeat("─", 70))
		fmt.Println()

		output := search.FormatForCLI(results, true)
		fmt.Println(output)
	}

	return nil
}
