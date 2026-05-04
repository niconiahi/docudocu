package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/niconiahi/docudocu/internal/db"
	"github.com/niconiahi/docudocu/internal/embedding"
	"github.com/niconiahi/docudocu/internal/indexer"
	"github.com/niconiahi/docudocu/internal/search"
)

// Integration tests for: indexing documentation from local files
//
// Pipeline: markdown files → normalize → parse → chunk → embed → vector index → BM25 index
//
// Parent issue: DOC-7 (Step 2: Index Command)

func TestIndexDocumentation_FullPipeline(test *testing.T) {
	// Setup temp directories
	temp_dir := test.TempDir()
	os.Setenv("DOCUDOCU_DATA_DIR", temp_dir)
	defer os.Unsetenv("DOCUDOCU_DATA_DIR")

	target_id := "svelte"
	version := "5.0.0"

	// Create mock documentation files
	docs_dir := filepath.Join(temp_dir, "targets", target_id, "versions", version, "documentation")
	if err := os.MkdirAll(docs_dir, 0755); err != nil {
		test.Fatalf("Failed to create docs dir: %v", err)
	}

	// Write test markdown files
	test_files := map[string]string{
		"01-introduction.md": `# Introduction

Welcome to Svelte documentation.

## Getting Started

Svelte is a modern framework for building web applications.

### Installation

Run the following command:

` + "```bash\nnpm create svelte@latest my-app\n```" + `

## Core Concepts

Svelte uses $state for reactive state management.
`,
		"02-reactivity.md": `# Reactivity

## Using $state

The $state rune declares reactive state:

` + "```svelte\n<script>\n  let count = $state(0);\n</script>\n```" + `

## Using $derived

Derived values update automatically:

` + "```svelte\n<script>\n  let count = $state(0);\n  let doubled = $derived(count * 2);\n</script>\n```" + `
`,
	}

	for filename, content := range test_files {
		path := filepath.Join(docs_dir, filename)
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			test.Fatalf("Failed to write %s: %v", filename, err)
		}
	}

	// Create mock Ollama server
	embedding_call_count := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			json.NewEncoder(w).Encode(map[string]interface{}{
				"models": []map[string]string{
					{"name": "gte-Qwen2-1.5B-instruct:latest"},
				},
			})
		case "/api/embeddings":
			embedding_call_count++
			emb := make([]float32, 1536)
			for i := range emb {
				emb[i] = float32(embedding_call_count) * 0.001 * float32(i%100)
			}
			json.NewEncoder(w).Encode(map[string]interface{}{
				"embedding": emb,
			})
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer server.Close()

	ctx := context.Background()

	// Step 1: Find markdown files
	md_files, err := find_markdown_files(docs_dir)
	if err != nil {
		test.Fatalf("Failed to find markdown files: %v", err)
	}

	if len(md_files) != 2 {
		test.Errorf("Expected 2 markdown files, got %d", len(md_files))
	}

	// Step 2: Process files (normalize → parse → chunk)
	var all_chunks []indexer.Chunk

	for _, file_path := range md_files {
		content, err := os.ReadFile(file_path)
		if err != nil {
			test.Fatalf("Failed to read %s: %v", file_path, err)
		}

		normalized := indexer.Normalize(content)
		rel_path, _ := filepath.Rel(docs_dir, file_path)
		doc, err := indexer.Parse(rel_path, normalized.Content)
		if err != nil {
			test.Fatalf("Failed to parse %s: %v", rel_path, err)
		}

		chunks := indexer.GenerateChunks(doc, target_id, version)
		all_chunks = append(all_chunks, chunks...)
	}

	if len(all_chunks) == 0 {
		test.Fatal("Expected chunks to be generated")
	}

	test.Logf("Generated %d chunks from %d files", len(all_chunks), len(md_files))

	// Step 3: Store chunks in database
	database, err := db.OpenMemory()
	if err != nil {
		test.Fatalf("Failed to open database: %v", err)
	}
	defer database.Close()

	if err := database.SaveChunks(all_chunks); err != nil {
		test.Fatalf("Failed to save chunks: %v", err)
	}

	count, _ := database.CountChunks(target_id, version)
	if count != len(all_chunks) {
		test.Errorf("Expected %d chunks in database, got %d", len(all_chunks), count)
	}

	// Step 4: Generate embeddings
	ollama := embedding.NewOllamaClient(embedding.WithURL(server.URL))

	var embeddings [][]float32
	for _, chunk := range all_chunks {
		emb, err := ollama.Embed(ctx, chunk.Content)
		if err != nil {
			test.Fatalf("Failed to embed chunk: %v", err)
		}
		embeddings = append(embeddings, emb)
	}

	if len(embeddings) != len(all_chunks) {
		test.Errorf("Expected %d embeddings, got %d", len(all_chunks), len(embeddings))
	}

	// Step 5: Build vector index
	vector_index := search.NewVectorIndex()
	for i, chunk := range all_chunks {
		if err := vector_index.Add(chunk.ID, embeddings[i]); err != nil {
			test.Fatalf("Failed to add vector: %v", err)
		}
	}

	if vector_index.Count() != len(all_chunks) {
		test.Errorf("Expected %d vectors, got %d", len(all_chunks), vector_index.Count())
	}

	// Test vector search
	vector_results := vector_index.Search(embeddings[0], 3)
	if len(vector_results) == 0 {
		test.Error("Expected vector search results")
	}

	// Step 6: Build BM25 index
	bm25_index := search.NewBM25Index()
	for _, chunk := range all_chunks {
		bm25_index.Add(chunk.ID, chunk.Content)
	}

	if bm25_index.Count() != len(all_chunks) {
		test.Errorf("Expected %d documents in BM25, got %d", len(all_chunks), bm25_index.Count())
	}

	// Test BM25 search
	bm25_results := bm25_index.Search("$state reactive", 3)
	if len(bm25_results) == 0 {
		test.Error("Expected BM25 search results for '$state reactive'")
	}

	// Step 7: Persist indexes
	index_dir := filepath.Join(temp_dir, "indexes", target_id)
	os.MkdirAll(index_dir, 0755)

	vector_path := filepath.Join(index_dir, "vectors.gob")
	if err := vector_index.Save(vector_path); err != nil {
		test.Fatalf("Failed to save vector index: %v", err)
	}

	bm25_path := filepath.Join(index_dir, "bm25.gob")
	if err := bm25_index.Save(bm25_path); err != nil {
		test.Fatalf("Failed to save BM25 index: %v", err)
	}

	// Verify files exist
	if _, err := os.Stat(vector_path); os.IsNotExist(err) {
		test.Error("Vector index file not created")
	}
	if _, err := os.Stat(bm25_path); os.IsNotExist(err) {
		test.Error("BM25 index file not created")
	}

	// Step 8: Reload indexes and verify
	loaded_vector := search.NewVectorIndex()
	if err := loaded_vector.Load(vector_path); err != nil {
		test.Fatalf("Failed to load vector index: %v", err)
	}
	if loaded_vector.Count() != vector_index.Count() {
		test.Errorf("Loaded vector count mismatch: expected %d, got %d", vector_index.Count(), loaded_vector.Count())
	}

	loaded_bm25 := search.NewBM25Index()
	if err := loaded_bm25.Load(bm25_path); err != nil {
		test.Fatalf("Failed to load BM25 index: %v", err)
	}
	if loaded_bm25.Count() != bm25_index.Count() {
		test.Errorf("Loaded BM25 count mismatch: expected %d, got %d", bm25_index.Count(), loaded_bm25.Count())
	}

	test.Logf("Full pipeline passed: %d chunks indexed", len(all_chunks))
}

func TestIndexDocumentation_DevTokensSearchable(test *testing.T) {
	// Verify Svelte-specific tokens are preserved and searchable

	content := `# Reactivity

## Runes

Use $state for reactive variables:

` + "```svelte\n<script>\n  let count = $state(0);\n</script>\n\n<button on:click={() => count++}>\n  {count}\n</button>\n```" + `

Create files like +page.svelte and +layout.server.ts.

Install @sveltejs/kit for routing.
`

	normalized := indexer.Normalize([]byte(content))
	doc, err := indexer.Parse("test.md", normalized.Content)
	if err != nil {
		test.Fatalf("Parse failed: %v", err)
	}

	chunks := indexer.GenerateChunks(doc, "svelte", "5.0.0")
	if len(chunks) == 0 {
		test.Fatal("Expected chunks")
	}

	bm25 := search.NewBM25Index()
	for _, chunk := range chunks {
		bm25.Add(chunk.ID, chunk.Content)
	}

	// Dev tokens that must be searchable
	dev_tokens := []string{
		"$state",
		"on:click",
		"+page.svelte",
		"@sveltejs/kit",
	}

	for _, token := range dev_tokens {
		results := bm25.Search(token, 1)
		if len(results) == 0 {
			test.Errorf("Dev token %q not found in BM25 search", token)
		}
	}
}

func TestIndexDocumentation_ChunkMetadataComplete(test *testing.T) {
	// Verify all chunk metadata fields are populated

	content := `# Guide

## Installation

Install Svelte with npm.

## Usage

Create components in .svelte files.
`

	normalized := indexer.Normalize([]byte(content))
	doc, _ := indexer.Parse("guide.md", normalized.Content)
	chunks := indexer.GenerateChunks(doc, "svelte", "5.48.5")

	for _, chunk := range chunks {
		if chunk.ID == "" {
			test.Error("Chunk ID is empty")
		}
		if chunk.TargetID != "svelte" {
			test.Errorf("Expected TargetID 'svelte', got %q", chunk.TargetID)
		}
		if chunk.Version != "5.48.5" {
			test.Errorf("Expected Version '5.48.5', got %q", chunk.Version)
		}
		if chunk.FilePath != "guide.md" {
			test.Errorf("Expected FilePath 'guide.md', got %q", chunk.FilePath)
		}
		if chunk.Content == "" {
			test.Error("Chunk Content is empty")
		}
		if chunk.ContentHash == "" {
			test.Error("Chunk ContentHash is empty")
		}
		if chunk.TokenCount == 0 {
			test.Error("Chunk TokenCount is 0")
		}
	}
}

func TestIndexDocumentation_IncrementalByContentHash(test *testing.T) {
	// Verify incremental embedding works via content_hash lookup

	database, _ := db.OpenMemory()
	defer database.Close()

	chunk := indexer.Chunk{
		ID:          "chunk1",
		TargetID:    "svelte",
		Version:     "5.0.0",
		FilePath:    "test.md",
		Content:     "Test content",
		ContentHash: "abc123",
	}

	database.SaveChunk(&chunk)

	// Initially not embedded
	stored, _ := database.GetChunk("chunk1")
	if stored.EmbeddedAt != nil {
		test.Error("Expected EmbeddedAt to be nil initially")
	}

	// Mark as embedded
	database.MarkChunkEmbedded("chunk1")

	// Lookup by content_hash (how incremental works)
	existing, _ := database.GetChunkByContentHash("abc123")
	if existing == nil {
		test.Fatal("Expected to find chunk by content hash")
	}
	if existing.EmbeddedAt == nil {
		test.Error("Found chunk should have EmbeddedAt set")
	}
}

// Helper functions

func find_markdown_files(dir string) ([]string, error) {
	var files []string

	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && filepath.Ext(path) == ".md" {
			files = append(files, path)
		}
		return nil
	})

	return files, err
}
