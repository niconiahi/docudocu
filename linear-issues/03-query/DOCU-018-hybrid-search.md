# [DOCU-018] Search: Hybrid Retrieval Engine

## Summary

Implement hybrid search that combines BM25 (lexical) and vector (semantic) results for optimal retrieval.

## Context

Neither BM25 nor vector search alone is sufficient:
- BM25 excels at exact matches (`$state`, `+page.server.ts`)
- Vector excels at semantic matches ("manage state" → `$state` docs)

Hybrid search combines both for best results.

## Acceptance Criteria

- [ ] Queries both BM25 and vector indexes
- [ ] Combines results with configurable weights
- [ ] Normalizes scores to [0, 1] range
- [ ] Deduplicates results (same chunk from both sources)
- [ ] Returns unified ranked list
- [ ] Configurable top_k for each source and final output
- [ ] Supports source filtering (svelte only, svelte-kit only, or both)
- [ ] Search latency <100ms total

## Technical Notes

### Search Flow

```
Query: "how does $effect cleanup work"
                │
                ▼
┌───────────────────────────────────┐
│        Query Processing           │
│  • Tokenize for BM25              │
│  • Generate embedding for vector  │
└───────────────┬───────────────────┘
                │
        ┌───────┴───────┐
        ▼               ▼
┌─────────────┐   ┌─────────────┐
│    BM25     │   │   Vector    │
│   Top 50    │   │   Top 50    │
└──────┬──────┘   └──────┬──────┘
       │                 │
       └────────┬────────┘
                ▼
┌───────────────────────────────────┐
│         Score Fusion              │
│  score = α * bm25 + (1-α) * vec   │
│  α = 0.4 (default)                │
└───────────────┬───────────────────┘
                ▼
┌───────────────────────────────────┐
│           Dedupe                  │
│  Keep highest score per chunk     │
└───────────────┬───────────────────┘
                ▼
┌───────────────────────────────────┐
│         Final Top K               │
│  Return top 5-10 results          │
└───────────────────────────────────┘
```

### Interface

```go
type SearchEngine interface {
    search(ctx context.Context, req SearchRequest) (*SearchResponse, error)
}

type SearchRequest struct {
    Query       string
    SourceID    string   // "" = all sources, "svelte", "svelte-kit"
    TopK        int      // Final results to return (default: 5)
    BM25TopK    int      // BM25 candidates (default: 50)
    VectorTopK  int      // Vector candidates (default: 50)
    BM25Weight  float64  // α in fusion formula (default: 0.4)
}

type SearchResponse struct {
    Results    []SearchResult
    QueryTime  time.Duration
}

type SearchResult struct {
    Chunk        Chunk
    Score        float64  // Combined score [0, 1]
    BM25Score    float64  // Original BM25 score
    VectorScore  float64  // Original vector score
}
```

### Score Normalization

```go
// Min-max normalization within result set
func normalize_scores(results []ScoredResult) []ScoredResult {
    if len(results) == 0 {
        return results
    }
    
    min_score, max_score := results[len(results)-1].score, results[0].score
    if max_score == min_score {
        // All same score, normalize to 0.5
        for i := range results {
            results[i].score = 0.5
        }
        return results
    }
    
    for i := range results {
        results[i].score = (results[i].score - min_score) / (max_score - min_score)
    }
    return results
}
```

### Deduplication

```go
func dedupe(bm25_results, vec_results []ScoredResult) []ScoredResult {
    seen := make(map[string]ScoredResult)
    
    for _, r := range bm25_results {
        if existing, ok := seen[r.chunk_id]; ok {
            if r.score > existing.score {
                seen[r.chunk_id] = r
            }
        } else {
            seen[r.chunk_id] = r
        }
    }
    
    // Same for vec_results...
    
    return sort_by_score(values(seen))
}
```

## Sub-tasks

- [ ] Create `internal/search/engine.go`
- [ ] Implement `SearchEngine` interface
- [ ] Implement query embedding generation
- [ ] Implement parallel BM25 + vector search
- [ ] Implement score normalization
- [ ] Implement score fusion
- [ ] Implement deduplication
- [ ] Add source filtering
- [ ] Add unit tests
- [ ] Benchmark search latency

## Labels

`search`, `core`

## Estimate

3-4 hours
