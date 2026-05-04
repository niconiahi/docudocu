package commands

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/niconiahi/docudocu/internal/db"
	"github.com/niconiahi/docudocu/internal/embedding"
	"github.com/niconiahi/docudocu/internal/indexer"
	"github.com/niconiahi/docudocu/internal/license"
	"github.com/niconiahi/docudocu/internal/search"
	"github.com/niconiahi/docudocu/internal/storage"
	"github.com/niconiahi/docudocu/internal/targets"
	"github.com/niconiahi/docudocu/internal/version"
)

func Index(args []string) {
	if error := license.RequireLicense(); error != nil {
		fmt.Fprintln(os.Stderr, error)
		os.Exit(1)
	}

	var target_arg string

	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			target_arg = arg
		}
	}

	if target_arg == "" {
		fmt.Fprintln(os.Stderr, "Usage: docudocu index <target@version>")
		fmt.Fprintln(os.Stderr, "Example: docudocu index svelte@5.48.5")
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

	// Verify version exists
	if !version.Exists(target_id, version_number) {
		fmt.Fprintf(os.Stderr, "Version %s@%s not found.\n", target_id, version_number)
		fmt.Fprintf(os.Stderr, "Run 'docudocu update %s@%s' first.\n", target_id, version_number)
		os.Exit(1)
	}

	error = run_indexing_pipeline(target, version_number)
	if error != nil {
		fmt.Fprintf(os.Stderr, "Indexing failed: %v\n", error)
		os.Exit(1)
	}
}


func run_indexing_pipeline(target targets.Target, version_number string) error {
	start := time.Now()

	fmt.Printf("Indexing %s@%s...\n", target.Name, version_number)

	// 1. Check Ollama is running
	ctx := context.Background()
	ollama := embedding.NewOllamaClient()

	if error := ollama.Ping(ctx); error != nil {
		return fmt.Errorf("Ollama is not running. Please start Ollama first:\n  ollama serve\n\nThen pull the embedding model:\n  ollama pull %s", ollama.Model())
	}

	// Check model is available
	has_model, error := ollama.HasModel(ctx, ollama.Model())
	if error != nil {
		return fmt.Errorf("failed to check Ollama models: %w", error)
	}
	if !has_model {
		return fmt.Errorf("Embedding model not found. Please pull it first:\n  ollama pull %s", ollama.Model())
	}

	// 2. Open database
	database, error := db.Open()
	if error != nil {
		return fmt.Errorf("failed to open database: %w", error)
	}
	defer database.Close()

	// 3. Find documentation files
	docs_dir := storage.VersionDocsDir(target.ID, version_number)
	md_files, error := find_markdown_files(docs_dir)
	if error != nil {
		return fmt.Errorf("failed to find documentation files: %w", error)
	}

	if len(md_files) == 0 {
		return fmt.Errorf("no documentation files found in %s", docs_dir)
	}

	fmt.Printf("  Found %d documentation files\n", len(md_files))

	// 4. Process files: normalize -> parse -> chunk
	var all_chunks []indexer.Chunk

	for _, file_path := range md_files {
		content, error := os.ReadFile(file_path)
		if error != nil {
			fmt.Fprintf(os.Stderr, "  Warning: failed to read %s: %v\n", file_path, error)
			continue
		}

		// Normalize
		normalized := indexer.Normalize(content)

		// Get relative path for storage
		rel_path, _ := filepath.Rel(docs_dir, file_path)

		// Parse
		doc, error := indexer.Parse(rel_path, normalized.Content)
		if error != nil {
			fmt.Fprintf(os.Stderr, "  Warning: failed to parse %s: %v\n", rel_path, error)
			continue
		}

		// Generate chunks
		chunks := indexer.GenerateChunks(doc, target.ID, version_number)
		all_chunks = append(all_chunks, chunks...)
	}

	fmt.Printf("  Generated %d chunks\n", len(all_chunks))

	// 5. Store chunks in database
	if error := database.SaveChunks(all_chunks); error != nil {
		return fmt.Errorf("failed to save chunks: %w", error)
	}

	// 6. Determine which chunks need embedding (skip if content hash already embedded)
	var chunks_to_embed []indexer.Chunk

	for _, chunk := range all_chunks {
		existing, error := database.GetChunkByContentHash(chunk.ContentHash)
		if error != nil {
			return fmt.Errorf("failed to check existing embeddings: %w", error)
		}

		if existing == nil || existing.EmbeddedAt == nil {
			chunks_to_embed = append(chunks_to_embed, chunk)
		}
	}

	// 7. Generate embeddings
	fmt.Printf("  Embedding chunks... ")

	var embeddings [][]float32
	if len(chunks_to_embed) > 0 {
		texts := make([]string, len(chunks_to_embed))
		for i, chunk := range chunks_to_embed {
			texts[i] = chunk.Content
		}

		embeddings, error = ollama.EmbedBatch(ctx, texts, func(current, total int) {
			progress := float64(current) / float64(total)
			bar_width := 20
			filled := int(progress * float64(bar_width))
			bar := strings.Repeat("=", filled) + strings.Repeat(" ", bar_width-filled)
			fmt.Printf("\r  Embedding chunks... [%s] %d/%d", bar, current, total)
		})
		if error != nil {
			return fmt.Errorf("\nfailed to generate embeddings: %w", error)
		}

		// Mark chunks as embedded
		for _, chunk := range chunks_to_embed {
			database.MarkChunkEmbedded(chunk.ID)
		}

		fmt.Println()
	} else {
		fmt.Println("all chunks already embedded")
	}

	// 8. Build vector index
	fmt.Print("  Building vector index...")

	index_dir := storage.IndexDir(target.ID)
	vector_path := filepath.Join(index_dir, "vectors.gob")

	vector_index := search.NewVectorIndex()

	// Load existing vectors
	if error := vector_index.Load(vector_path); error != nil {
		return fmt.Errorf("failed to load existing vector index: %w", error)
	}

	// Add new embeddings
	for i, chunk := range chunks_to_embed {
		if error := vector_index.Add(chunk.ID, embeddings[i]); error != nil {
			return fmt.Errorf("failed to add vector: %w", error)
		}
	}

	if error := vector_index.Save(vector_path); error != nil {
		return fmt.Errorf("failed to save vector index: %w", error)
	}

	fmt.Println(" done")

	// 10. Build BM25 index
	fmt.Print("  Building BM25 index...")

	bm25_path := filepath.Join(index_dir, "bm25.gob")
	bm25_index := search.NewBM25Index()

	// For BM25, we always rebuild from all chunks to ensure consistency
	for _, chunk := range all_chunks {
		bm25_index.Add(chunk.ID, chunk.Content)
	}

	if error := bm25_index.Save(bm25_path); error != nil {
		return fmt.Errorf("failed to save BM25 index: %w", error)
	}

	fmt.Println(" done")

	// 11. Save index state
	state := &db.IndexState{
		TargetID:    target.ID,
		Version:     version_number,
		ContentHash: compute_content_hash(all_chunks),
		IndexedAt:   time.Now(),
		ChunkCount:  len(all_chunks),
	}

	if error := database.SaveIndexState(state); error != nil {
		return fmt.Errorf("failed to save index state: %w", error)
	}

	// Summary
	elapsed := time.Since(start)
	fmt.Printf("\nDone! Indexed %d chunks in %.1fs\n", len(all_chunks), elapsed.Seconds())

	return nil
}

func find_markdown_files(dir string) ([]string, error) {
	var files []string

	error := filepath.Walk(dir, func(path string, info os.FileInfo, error error) error {
		if error != nil {
			return error
		}

		if !info.IsDir() && strings.HasSuffix(strings.ToLower(path), ".md") {
			files = append(files, path)
		}

		return nil
	})

	return files, error
}

func compute_content_hash(chunks []indexer.Chunk) string {
	// Combine all chunk hashes for a composite hash
	var hashes []string
	for _, chunk := range chunks {
		hashes = append(hashes, chunk.ContentHash)
	}
	return indexer.Normalize([]byte(strings.Join(hashes, ""))).ContentHash
}
