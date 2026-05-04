package db

import (
	"testing"
	"time"

	"github.com/niconiahi/docudocu/internal/indexer"
)

func TestOpenMemory(test *testing.T) {
	database, error := OpenMemory()
	if error != nil {
		test.Fatalf("Failed to open memory database: %v", error)
	}
	defer database.Close()
}

func TestMigration(test *testing.T) {
	database, error := OpenMemory()
	if error != nil {
		test.Fatalf("Failed to open database: %v", error)
	}
	defer database.Close()

	// Verify tables exist by querying them
	_, error = database.conn.Exec("SELECT 1 FROM index_state LIMIT 1")
	if error != nil {
		test.Error("index_state table not created")
	}

	_, error = database.conn.Exec("SELECT 1 FROM chunks LIMIT 1")
	if error != nil {
		test.Error("chunks table not created")
	}
}

func TestSaveAndGetIndexState(test *testing.T) {
	database, _ := OpenMemory()
	defer database.Close()

	state := &IndexState{
		TargetID:    "svelte",
		Version:     "5.48.5",
		ContentHash: "abc123",
		IndexedAt:   time.Now().Truncate(time.Second),
		ChunkCount:  42,
	}

	error := database.SaveIndexState(state)
	if error != nil {
		test.Fatalf("Failed to save index state: %v", error)
	}

	retrieved, error := database.GetIndexState("svelte", "5.48.5")
	if error != nil {
		test.Fatalf("Failed to get index state: %v", error)
	}

	if retrieved == nil {
		test.Fatal("Expected index state, got nil")
	}

	if retrieved.TargetID != "svelte" {
		test.Errorf("Expected target 'svelte', got %q", retrieved.TargetID)
	}
	if retrieved.Version != "5.48.5" {
		test.Errorf("Expected version '5.48.5', got %q", retrieved.Version)
	}
	if retrieved.ContentHash != "abc123" {
		test.Errorf("Expected hash 'abc123', got %q", retrieved.ContentHash)
	}
	if retrieved.ChunkCount != 42 {
		test.Errorf("Expected chunk count 42, got %d", retrieved.ChunkCount)
	}
}

func TestGetIndexState_NotFound(test *testing.T) {
	database, _ := OpenMemory()
	defer database.Close()

	state, error := database.GetIndexState("nonexistent", "1.0.0")
	if error != nil {
		test.Fatalf("Unexpected error: %v", error)
	}
	if state != nil {
		test.Error("Expected nil for nonexistent state")
	}
}

func TestSaveIndexState_Upsert(test *testing.T) {
	database, _ := OpenMemory()
	defer database.Close()

	// Save initial state
	state := &IndexState{
		TargetID:    "svelte",
		Version:     "5.48.5",
		ContentHash: "hash1",
		IndexedAt:   time.Now(),
		ChunkCount:  10,
	}
	database.SaveIndexState(state)

	// Update with new values
	state.ContentHash = "hash2"
	state.ChunkCount = 20
	database.SaveIndexState(state)

	// Verify update
	retrieved, _ := database.GetIndexState("svelte", "5.48.5")
	if retrieved.ContentHash != "hash2" {
		test.Errorf("Expected updated hash 'hash2', got %q", retrieved.ContentHash)
	}
	if retrieved.ChunkCount != 20 {
		test.Errorf("Expected updated count 20, got %d", retrieved.ChunkCount)
	}
}

func TestSaveAndGetChunk(test *testing.T) {
	database, _ := OpenMemory()
	defer database.Close()

	chunk := &indexer.Chunk{
		ID:          "chunk123",
		TargetID:    "svelte",
		Version:     "5.48.5",
		FilePath:    "01-intro/overview.md",
		HeadingPath: []string{"Introduction", "Overview"},
		Anchor:      "overview",
		Content:     "This is the content.",
		ContentHash: "contenthash123",
		HasCode:     true,
		TokenCount:  50,
	}

	error := database.SaveChunk(chunk)
	if error != nil {
		test.Fatalf("Failed to save chunk: %v", error)
	}

	retrieved, error := database.GetChunk("chunk123")
	if error != nil {
		test.Fatalf("Failed to get chunk: %v", error)
	}

	if retrieved == nil {
		test.Fatal("Expected chunk, got nil")
	}

	if retrieved.ID != "chunk123" {
		test.Errorf("Expected ID 'chunk123', got %q", retrieved.ID)
	}
	if retrieved.FilePath != "01-intro/overview.md" {
		test.Errorf("Expected file path '01-intro/overview.md', got %q", retrieved.FilePath)
	}
	if len(retrieved.HeadingPath) != 2 {
		test.Errorf("Expected heading path length 2, got %d", len(retrieved.HeadingPath))
	}
	if retrieved.HeadingPath[0] != "Introduction" {
		test.Errorf("Expected heading path[0] 'Introduction', got %q", retrieved.HeadingPath[0])
	}
	if retrieved.HasCode != true {
		test.Error("Expected HasCode=true")
	}
}

func TestGetChunk_NotFound(test *testing.T) {
	database, _ := OpenMemory()
	defer database.Close()

	chunk, error := database.GetChunk("nonexistent")
	if error != nil {
		test.Fatalf("Unexpected error: %v", error)
	}
	if chunk != nil {
		test.Error("Expected nil for nonexistent chunk")
	}
}

func TestSaveChunks_Batch(test *testing.T) {
	database, _ := OpenMemory()
	defer database.Close()

	chunks := []indexer.Chunk{
		{ID: "chunk1", TargetID: "svelte", Version: "5.48.5", FilePath: "a.md", Content: "A", ContentHash: "ha"},
		{ID: "chunk2", TargetID: "svelte", Version: "5.48.5", FilePath: "b.md", Content: "B", ContentHash: "hb"},
		{ID: "chunk3", TargetID: "svelte", Version: "5.48.5", FilePath: "c.md", Content: "C", ContentHash: "hc"},
	}

	error := database.SaveChunks(chunks)
	if error != nil {
		test.Fatalf("Failed to save chunks: %v", error)
	}

	count, _ := database.CountChunks("svelte", "5.48.5")
	if count != 3 {
		test.Errorf("Expected 3 chunks, got %d", count)
	}
}

func TestGetChunksByVersion(test *testing.T) {
	database, _ := OpenMemory()
	defer database.Close()

	chunks := []indexer.Chunk{
		{ID: "c1", TargetID: "svelte", Version: "5.48.5", FilePath: "a.md", Content: "A", ContentHash: "ha"},
		{ID: "c2", TargetID: "svelte", Version: "5.48.5", FilePath: "b.md", Content: "B", ContentHash: "hb"},
		{ID: "c3", TargetID: "svelte", Version: "5.0.0", FilePath: "c.md", Content: "C", ContentHash: "hc"},
	}
	database.SaveChunks(chunks)

	retrieved, error := database.GetChunksByVersion("svelte", "5.48.5")
	if error != nil {
		test.Fatalf("Failed to get chunks: %v", error)
	}

	if len(retrieved) != 2 {
		test.Errorf("Expected 2 chunks for version 5.48.5, got %d", len(retrieved))
	}
}

func TestGetChunkByContentHash(test *testing.T) {
	database, _ := OpenMemory()
	defer database.Close()

	chunk := &indexer.Chunk{
		ID:          "chunk1",
		TargetID:    "svelte",
		Version:     "5.48.5",
		FilePath:    "test.md",
		Content:     "Content",
		ContentHash: "unique_hash_123",
	}
	database.SaveChunk(chunk)

	retrieved, error := database.GetChunkByContentHash("unique_hash_123")
	if error != nil {
		test.Fatalf("Failed to get chunk by hash: %v", error)
	}

	if retrieved == nil {
		test.Fatal("Expected chunk, got nil")
	}
	if retrieved.ID != "chunk1" {
		test.Errorf("Expected ID 'chunk1', got %q", retrieved.ID)
	}
}

func TestMarkChunkEmbedded(test *testing.T) {
	database, _ := OpenMemory()
	defer database.Close()

	chunk := &indexer.Chunk{
		ID:          "chunk1",
		TargetID:    "svelte",
		Version:     "5.48.5",
		FilePath:    "test.md",
		Content:     "Content",
		ContentHash: "hash",
	}
	database.SaveChunk(chunk)

	// Initially not embedded
	retrieved, _ := database.GetChunk("chunk1")
	if retrieved.EmbeddedAt != nil {
		test.Error("Expected EmbeddedAt to be nil initially")
	}

	// Mark as embedded
	error := database.MarkChunkEmbedded("chunk1")
	if error != nil {
		test.Fatalf("Failed to mark chunk embedded: %v", error)
	}

	// Verify
	retrieved, _ = database.GetChunk("chunk1")
	if retrieved.EmbeddedAt == nil {
		test.Error("Expected EmbeddedAt to be set")
	}
}

func TestGetUnembeddedChunks(test *testing.T) {
	database, _ := OpenMemory()
	defer database.Close()

	chunks := []indexer.Chunk{
		{ID: "c1", TargetID: "svelte", Version: "5.48.5", FilePath: "a.md", Content: "A", ContentHash: "ha"},
		{ID: "c2", TargetID: "svelte", Version: "5.48.5", FilePath: "b.md", Content: "B", ContentHash: "hb"},
	}
	database.SaveChunks(chunks)

	// Mark one as embedded
	database.MarkChunkEmbedded("c1")

	unembedded, error := database.GetUnemedddedChunks("svelte", "5.48.5")
	if error != nil {
		test.Fatalf("Failed to get unembedded chunks: %v", error)
	}

	if len(unembedded) != 1 {
		test.Errorf("Expected 1 unembedded chunk, got %d", len(unembedded))
	}
	if unembedded[0].ID != "c2" {
		test.Errorf("Expected unembedded chunk 'c2', got %q", unembedded[0].ID)
	}
}

func TestDeleteChunksByVersion(test *testing.T) {
	database, _ := OpenMemory()
	defer database.Close()

	chunks := []indexer.Chunk{
		{ID: "c1", TargetID: "svelte", Version: "5.48.5", FilePath: "a.md", Content: "A", ContentHash: "ha"},
		{ID: "c2", TargetID: "svelte", Version: "5.0.0", FilePath: "b.md", Content: "B", ContentHash: "hb"},
	}
	database.SaveChunks(chunks)

	error := database.DeleteChunksByVersion("svelte", "5.48.5")
	if error != nil {
		test.Fatalf("Failed to delete chunks: %v", error)
	}

	count, _ := database.CountChunks("svelte", "5.48.5")
	if count != 0 {
		test.Errorf("Expected 0 chunks after delete, got %d", count)
	}

	// Other version should remain
	count, _ = database.CountChunks("svelte", "5.0.0")
	if count != 1 {
		test.Errorf("Expected 1 chunk for other version, got %d", count)
	}
}

func TestCountChunks(test *testing.T) {
	database, _ := OpenMemory()
	defer database.Close()

	count, _ := database.CountChunks("svelte", "5.48.5")
	if count != 0 {
		test.Errorf("Expected 0 chunks initially, got %d", count)
	}

	chunks := []indexer.Chunk{
		{ID: "c1", TargetID: "svelte", Version: "5.48.5", FilePath: "a.md", Content: "A", ContentHash: "ha"},
		{ID: "c2", TargetID: "svelte", Version: "5.48.5", FilePath: "b.md", Content: "B", ContentHash: "hb"},
	}
	database.SaveChunks(chunks)

	count, _ = database.CountChunks("svelte", "5.48.5")
	if count != 2 {
		test.Errorf("Expected 2 chunks, got %d", count)
	}
}
