# [DOCU-019] Search: Result Deduplication

## Summary

Implement deduplication to remove near-duplicate chunks and cap results per page.

## Context

Documentation often repeats content. Without dedup, search results can be redundant and waste context tokens.

## Acceptance Criteria

- [ ] Remove near-duplicate chunks (>0.9 similarity)
- [ ] Cap max 2 chunks per page
- [ ] Preserve highest-scoring chunk when deduping
- [ ] Maintain sorted order after dedup

## Technical Notes

```go
type DedupConfig struct {
    SimilarityThreshold float32 // 0.9
    MaxPerPage          int     // 2
}

func deduplicate(results []SearchResult, config DedupConfig) []SearchResult
```

### Near-Duplicate Detection

- Compare content_hash first (exact match)
- If different, compute Jaccard similarity of token sets
- If > threshold, keep higher-scoring one

## Sub-tasks

- [ ] Implement content_hash exact match dedup
- [ ] Implement Jaccard similarity calculation
- [ ] Implement per-page capping
- [ ] Integrate with search engine
- [ ] Add unit tests

## Dependencies

- DOCU-018 (hybrid search engine)

## Labels

`search`, `core`

## Estimate

2 hours
