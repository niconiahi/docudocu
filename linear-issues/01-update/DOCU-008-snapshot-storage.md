# [DOCU-008] Snapshot Storage

## Summary

Implement snapshot creation and storage from fetched content.

## Context

Each `update` creates a new snapshot with the raw content, metadata, and a manifest. Previous snapshots are preserved.

## Acceptance Criteria

- [ ] Generate snapshot_id: `snap_YYYYMMDD_HHMMSS`
- [ ] Store `raw.txt` (the fetched llms.txt content)
- [ ] Store `meta.json` with fetch metadata
- [ ] Update `current` symlink to new snapshot
- [ ] Preserve previous snapshots (no auto-delete)
- [ ] Skip update if content_hash unchanged (already up to date)

## File Formats

### meta.json

```json
{
  "snapshot_id": "snap_20260127_143022",
  "source_id": "svelte",
  "fetched_at": "2026-01-27T14:30:22Z",
  "content_hash": "a1b2c3d4...",
  "feed_url": "https://svelte.dev/docs/svelte/llms.txt",
  "size_bytes": 130048
}
```

## Technical Notes

```go
type Snapshot struct {
    ID           string
    SourceID     string
    FetchedAt    time.Time
    ContentHash  string
    FeedURL      string
    SizeBytes    int64
}

func create_snapshot(source string, result *FetchResult) (*Snapshot, error)
func get_current_snapshot(source string) (*Snapshot, error)
func list_snapshots(source string) ([]Snapshot, error)
```

## Dependencies

- DOCU-005 (data directory structure)
- DOCU-007 (HTTP fetcher)

## Labels

`core`, `storage`

## Estimate

2-3 hours
