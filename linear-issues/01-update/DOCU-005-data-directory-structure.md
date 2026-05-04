# [DOCU-005] Data Directory Structure

## Summary

Define and implement the local data directory structure for snapshots, indexes, and database.

## Context

Docudocu stores all data locally in a predictable, user-accessible location. This structure must be established before any data operations.

## Acceptance Criteria

- [ ] Base directory: `~/.docudocu/` (macOS/Linux) or `%USERPROFILE%\.docudocu\` (Windows)
- [ ] Create directory structure on first use
- [ ] Helper functions: `data_dir()`, `source_dir(source)`, `snapshot_dir(source, id)`
- [ ] Respect `DOCUDOCU_DATA_DIR` env var override

## Directory Structure

```
~/.docudocu/
├── license.key
├── sources/
│   ├── svelte/
│   │   ├── snapshots/
│   │   │   └── <snapshot_id>/
│   │   │       ├── raw.txt
│   │   │       ├── manifest.json
│   │   │       └── meta.json
│   │   └── current -> snapshots/<id>/
│   └── svelte-kit/
│       └── ...
├── db/
│   └── docudocu.sqlite
└── indexes/
    ├── svelte/
    │   ├── bm25.idx
    │   └── vectors.idx
    └── svelte-kit/
        └── ...
```

## Technical Notes

```go
func data_dir() string
func source_dir(source string) string
func snapshots_dir(source string) string
func snapshot_dir(source, snapshot_id string) string
func current_snapshot_dir(source string) string
func index_dir(source string) string
func db_path() string
func ensure_data_dirs() error
```

## Dependencies

- None

## Labels

`core`, `storage`

## Estimate

1-2 hours
