# [DOCU-022] CLI: `docudocu <source> status` Command

## Summary

Implement `docudocu svelte status` and `docudocu svelte-kit status` commands.

## Context

Users need to check the health of their local docs: snapshot info, index status, and diagnostics.

## Acceptance Criteria

- [ ] Command: `docudocu <source> status`
- [ ] Protected by license gate
- [ ] Show current snapshot info
- [ ] Show index status (exists, chunk_count, last indexed)
- [ ] Show Ollama status (running, model available)
- [ ] Indicate if update/reindex needed

## CLI UX

```
$ docudocu svelte status

Svelte Documentation Status
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Snapshot
  ID:         snap_20260127_143022
  Fetched:    2026-01-27 14:30:22
  Size:       127 KB
  Hash:       a1b2c3d4...

Index
  Status:     Ready ✓
  Chunks:     312
  Indexed:    2026-01-27 14:32:45
  BM25:       ~/.docudocu/indexes/svelte/bm25.idx (1.2 MB)
  Vectors:    ~/.docudocu/indexes/svelte/vectors.idx (4.8 MB)

Ollama
  Status:     Running ✓
  Model:      gte-Qwen2-1.5B-instruct ✓
```

### No Snapshot

```
$ docudocu svelte status

Svelte Documentation Status
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Snapshot
  Status:     Not found
  
  Run 'docudocu svelte update' to fetch docs.
```

### Stale Index

```
$ docudocu svelte status

Svelte Documentation Status
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Snapshot
  ID:         snap_20260127_143022
  Fetched:    2026-01-27 14:30:22

Index
  Status:     Stale ⚠
  Reason:     Index is from older snapshot (snap_20260125_091500)
  
  Run 'docudocu svelte index' to rebuild.
```

## Technical Notes

```go
func status_action(source_id string) cli.ActionFunc {
    return func(c *cli.Context) error {
        snapshot := get_current_snapshot(source_id)
        index_info := get_index_info(source_id)
        ollama_status := check_ollama()
        
        return print_status(snapshot, index_info, ollama_status)
    }
}

type IndexInfo struct {
    Exists       bool
    ChunkCount   int
    IndexedAt    time.Time
    SnapshotID   string
    BM25Size     int64
    VectorSize   int64
}
```

## Dependencies

- DOCU-004 (protected command wrapper)
- DOCU-008 (snapshot storage)
- DOCU-014 (Ollama client)

## Sub-tasks

- [ ] Implement snapshot info retrieval
- [ ] Implement index info retrieval
- [ ] Implement Ollama health check
- [ ] Implement stale detection
- [ ] Implement formatted output
- [ ] Add unit tests

## Labels

`cli`, `diagnostics`

## Estimate

2 hours
