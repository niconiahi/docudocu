# [DOCU-016] Indexer: BM25 Lexical Index

## Summary

Implement BM25-based lexical search index with dev-token-preserving tokenization.

## Context

Vector search alone misses exact matches for:
- Runes: `$state`, `$derived`, `$effect`
- File conventions: `+page.server.ts`, `hooks.server.js`
- Packages: `@sveltejs/kit`

A lexical index (BM25) complements vectors for hybrid search.

## Acceptance Criteria

- [ ] Custom tokenizer preserves dev tokens:
  - `$state` → single token `$state`
  - `+page.server.ts` → single token `+page.server.ts`
  - `@sveltejs/kit` → single token `@sveltejs/kit`
  - `on:click` → single token `on:click`
  - `bind:value` → single token `bind:value`
- [ ] Standard word tokenization for prose
- [ ] Case-insensitive search
- [ ] BM25 ranking (k1=1.2, b=0.75 defaults)
- [ ] Indexes multiple fields:
  - `content` (main text)
  - `heading` (heading_path joined)
- [ ] Supports filtering by source_id
- [ ] Persists to disk (survives restart)
- [ ] Fast top-K retrieval (<50ms for 1000 chunks)

## Technical Notes

### Tokenizer Rules

Preserve as single tokens:
```
Pattern                  Examples
-----------------------  ----------------------------------
\$\w+(\.\w+)?           $state, $derived, $effect.pre
\+[\w.]+                +page.svelte, +page.server.ts
@[\w/-]+                @sveltejs/kit, @sveltejs/adapter-node
\w+:\w+                 on:click, bind:value, use:action
[\w.]+\.(js|ts|svelte)  hooks.server.js, svelte.config.js
```

Standard tokenization:
- Split on whitespace and punctuation
- Lowercase
- Remove stopwords (optional)

### Index Interface

```go
type BM25Index interface {
    // Add document to index
    add(chunk Chunk) error
    
    // Batch add
    add_batch(chunks []Chunk) error
    
    // Search with optional source filter
    search(query string, source_id string, top_k int) ([]BM25Result, error)
    
    // Persist to disk
    save(path string) error
    
    // Load from disk
    load(path string) error
    
    // Clear all documents
    clear() error
}

type BM25Result struct {
    ChunkID string
    Score   float64
}
```

### Storage Options

1. **Custom implementation** (~200 lines)
   - Inverted index in memory
   - Serialize to gob/json

2. **bleve** (full-text search library)
   - More features, larger dependency
   - Built-in persistence

Recommendation: Start with bleve for speed, consider custom later if needed.

## Sub-tasks

- [ ] Create `internal/search/` package
- [ ] Implement custom tokenizer with dev-token rules
- [ ] Implement BM25 scoring
- [ ] Implement inverted index structure
- [ ] Implement `add()` and `add_batch()`
- [ ] Implement `search()` with source filtering
- [ ] Implement `save()` / `load()` persistence
- [ ] Add unit tests
- [ ] Benchmark search latency

## Labels

`indexer`, `search`, `bm25`

## Estimate

4-5 hours
