# [DOCU-009] CLI: `docudocu <source> update` Command

## Summary

Implement the `update` command that fetches latest documentation and stores it as a new snapshot.

## Context

This is the only command that requires network access. It orchestrates the fetcher and snapshot storage to create a new snapshot of the documentation.

## Acceptance Criteria

- [ ] Commands:
  - `docudocu svelte update`
  - `docudocu svelte-kit update`
- [ ] Protected by license verification
- [ ] Shows progress during fetch:
  ```
  Fetching Svelte docs from svelte.dev...
  ✓ Downloaded 127 KB
  ✓ Snapshot saved: snap_20260127_143022

  Run 'docudocu svelte index' to rebuild the search index.
  ```
- [ ] Handles fetch errors gracefully with actionable messages
- [ ] Detects unchanged content (same hash as current):
  ```
  Fetching Svelte docs from svelte.dev...
  ✓ Downloaded 127 KB
  ℹ Content unchanged since last update (snap_20260125_091500)
  ```
- [ ] Shows diff summary if content changed:
  ```
  Fetching Svelte docs from svelte.dev...
  ✓ Downloaded 129 KB (+2 KB)
  ✓ Snapshot saved: snap_20260127_143022
  ```

## Technical Notes

### Command Structure

```go
var svelte_cmd = &cli.Command{
    Name:  "svelte",
    Usage: "Manage Svelte documentation",
    Subcommands: []*cli.Command{
        {
            Name:   "update",
            Usage:  "Fetch latest Svelte docs",
            Action: update_action("svelte"),
        },
        // ... index, query, status
    },
}
```

### Update Flow

```
1. Resolve source config (URL, name)
2. Fetch from URL
3. Compare content_hash with current snapshot
4. If unchanged: print info, exit
5. If changed: save new snapshot, update symlink
6. Print summary
```

### Dependencies

- DOCU-004 (protected command wrapper)
- DOCU-006 (source configuration)
- DOCU-007 (HTTP fetcher)
- DOCU-008 (snapshot storage)

## Sub-tasks

- [ ] Implement `update_action(source_id)` factory
- [ ] Wire up fetcher and snapshot storage
- [ ] Implement unchanged content detection
- [ ] Implement progress/status output
- [ ] Implement error handling with user-friendly messages
- [ ] Add integration test

## Labels

`cli`, `updater`

## Estimate

2 hours
