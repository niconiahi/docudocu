# [DOCU-030] CLI: `docudocu sync` Command

## Summary

Implement the sync command that automatically downloads and indexes documentation for all supported libraries in a project.

## Context

Users want to sync documentation for their entire project without manually running update/index for each library. The sync command reads package.json, finds supported libraries, and syncs them.

## Acceptance Criteria

- [ ] Find package.json in current directory (or accept path argument)
- [ ] Find pnpm-lock.yaml in same directory as package.json
- [ ] Parse dependencies and filter to supported targets
- [ ] Display found libraries before syncing
- [ ] For each supported library:
  - [ ] Get pinned version from lockfile
  - [ ] Run update if not already downloaded
  - [ ] Run index if not already indexed
- [ ] Show progress and summary

## CLI Interface

```bash
# Sync from current directory
docudocu sync

# Sync from specific path
docudocu sync /path/to/project

# Example output
Found 2 supported libraries:
  svelte@5.48.5
  @sveltejs/kit@2.15.0

Syncing svelte@5.48.5...
  Downloading... done
  Indexing... done

Syncing @sveltejs/kit@2.15.0...
  Already downloaded
  Indexing... done

Sync complete!
```

## Technical Notes

```go
// internal/commands/sync.go

func Sync(args []string)

func find_package_json(start_dir string) (string, error)
func find_lockfile(package_json_dir string) (string, error)
func run_sync(package_json_path string, lockfile_path string) error
```

**Flow**:
1. Locate package.json and lockfile
2. Parse package.json for dependencies
3. Filter to supported targets (using `targets.GetByPackageName`)
4. For each supported target:
   - Look up version in lockfile
   - Check if version exists locally
   - If not, call update logic
   - Check if indexed
   - If not, call index logic
5. Print summary

## Dependencies

- DOCU-028 (package.json parser)
- DOCU-029 (pnpm lockfile parser)
- Existing update command logic
- Existing index command logic

## Labels

`sync`, `cli`

## Estimate

3-4 hours
