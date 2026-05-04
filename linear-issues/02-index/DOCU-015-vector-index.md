# [DOCU-015] Indexer: Vector Index (chromem-go)

## Summary

Implement vector storage and approximate nearest neighbor (ANN) search for semantic retrieval.

## Context

Vector embeddings enable semantic search ("how do I manage state" matches "$state" docs). We need:
- Efficient storage of embedding vectors
- Fast ANN search (HNSW algorithm)
- Persistence to disk

## Acceptance Criteria

- [ ] Stores embedding vectors keyed by chunk_id
- [ ] Supports vector dimension from Qwen model (likely 1536 or 1024)
- [ ] HNSW index for fast approximate search
- [ ] Cosine similarity metric
- [ ] Top-K search with score normalization (0-1)
- [ ] Source filtering (search within svelte OR svelte-kit)
- [ ] Persists to disk
- [ ] Add/update/delete operations
- [ ] Search latency <20ms for 1000 vectors

## Technical Notes

### Interface

```go
type VectorIndex interface {
    // Add single vector
    add(chunk_id string, source_id string, vector []float32) error
    
    // Batch add
    add_batch(items []VectorItem) error
    
    // Search nearest neighbors
    search(vector []float32, source_id string, top_k int) ([]VectorResult, error)
    
    // Delete by chunk_id
    delete(chunk_id string) error
    
    // Persist to disk
    save(path string) error
    
    // Load from disk
    load(path string) error
    
    // Get vector count
    count() int
}

type VectorItem struct {
    ChunkID  string
    SourceID string
    Vector   []float32
}

type VectorResult struct {
    ChunkID string
    Score   float64 // Normalized 0-1 (higher = more similar)
}
```

### Implementation Options

1. **chromem-go** (recommended)
   - Pure Go, no CGO
   - Built-in HNSW
   - Persistent storage
   - `github.com/philippgille/chromem-go`

2. **hnswlib-go**
   - Go bindings for hnswlib
   - Requires CGO
   - Very fast

3. **Custom flat index** (POC only)
   - Brute-force cosine similarity
   - Fine for <1000 vectors
   - No persistence built-in

Recommendation: **chromem-go** for balance of simplicity and features.

### Score Normalization

Cosine similarity returns [-1, 1]. Normalize to [0, 1]:

```go
func normalize_score(cosine_sim float64) float64 {
    return (cosine_sim + 1) / 2
}
```

## Sub-tasks

- [ ] Evaluate chromem-go vs alternatives
- [ ] Implement `VectorIndex` interface
- [ ] Implement `add()` and `add_batch()`
- [ ] Implement `search()` with source filtering
- [ ] Implement `delete()`
- [ ] Implement `save()` / `load()`
- [ ] Add unit tests
- [ ] Benchmark search latency with 1000 vectors

## Labels

`indexer`, `search`, `vector`

## Estimate

3-4 hours
