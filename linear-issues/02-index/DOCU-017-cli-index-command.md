# [DOCU-017] CLI: `docudocu <source> index` Command

## Summary

Implement the `index` command that orchestrates parsing, chunking, embedding, and index building.

## Context

After `update` fetches docs, `index` processes them into searchable form. This is the main indexing pipeline orchestrator.

## Acceptance Criteria

- [ ] Commands:
  - `docudocu svelte index`
  - `docudocu svelte-kit index`
- [ ] Protected by license verification
- [ ] Reads current snapshot from storage
- [ ] Orchestrates full pipeline:
  1. Normalize text
  2. Parse structure
  3. Generate chunks
  4. Generate embeddings (with progress)
  5. Build BM25 index
  6. Build vector index
  7. Save all indexes
- [ ] Shows progress:
  ```
  Indexing Svelte docs (snap_20260127_143022)...

  ✓ Parsed 127 sections
  ✓ Generated 342 chunks
  ⠋ Generating embeddings... (127/342)
  ✓ Generated 342 embeddings
  ✓ Built BM25 index
  ✓ Built vector index

  Index complete:
    Chunks:     342
    BM25 terms: 8,432
    Vectors:    342
    Time:       23.4s
  ```
- [ ] Supports incremental mode (reuse embeddings by content_hash)
- [ ] `--full` flag to force complete reindex
- [ ] Handles Ollama not running:
  ```
  Error: Ollama is not running

  Start Ollama with: ollama serve
  Or if using Docker: docker start ollama

  Then retry: docudocu svelte index
  ```

## Technical Notes

### Pipeline Flow

```go
func index_action(source_id string) cli.ActionFunc {
    return func(c *cli.Context) error {
        // 1. Load current snapshot
        snapshot, content := load_current_snapshot(source_id)
        
        // 2. Normalize
        normalized := indexer.normalize(content)
        
        // 3. Parse
        doc := indexer.parse(normalized.content)
        
        // 4. Chunk
        chunks := indexer.chunk(doc, snapshot.id, source_id)
        
        // 5. Embed (with incremental check)
        embeddings := embed_chunks(chunks, c.Bool("full"))
        
        // 6. Store chunks
        store.insert_chunks(chunks)
        
        // 7. Build indexes
        bm25.add_batch(chunks)
        vector.add_batch(embeddings)
        
        // 8. Save
        bm25.save(index_path(source_id, "bm25"))
        vector.save(index_path(source_id, "vectors"))
        
        return nil
    }
}
```

### Incremental Embedding

```go
func embed_chunks(chunks []Chunk, force_all bool) []VectorItem {
    var to_embed []Chunk
    var existing []VectorItem
    
    for _, chunk := range chunks {
        if !force_all {
            // Check if we have embedding for this content_hash
            if cached := find_cached_embedding(chunk.content_hash); cached != nil {
                existing = append(existing, cached)
                continue
            }
        }
        to_embed = append(to_embed, chunk)
    }
    
    // Embed only new chunks
    new_embeddings := ollama.embed_batch(to_embed, progress_callback)
    
    return append(existing, new_embeddings...)
}
```

### Dependencies

- DOCU-004 (protected command wrapper)
- DOCU-008 (snapshot storage)
- DOCU-010 (text normalization)
- DOCU-011 (structure parsing)
- DOCU-012 (chunking)
- DOCU-014 (Ollama client)
- DOCU-015 (vector index)
- DOCU-016 (BM25 index)
- DOCU-013 (chunk storage)

## Sub-tasks

- [ ] Implement `index_action(source_id)` factory
- [ ] Wire up all pipeline components
- [ ] Implement progress reporting
- [ ] Implement incremental embedding logic
- [ ] Implement `--full` flag
- [ ] Implement Ollama health check with helpful error
- [ ] Add timing and stats output
- [ ] Add integration test

## Labels

`indexer`, `cli`, `orchestration`

## Estimate

3-4 hours
