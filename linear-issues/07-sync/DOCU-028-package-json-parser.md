# [DOCU-028] Package.json Parser

## Summary

Parse package.json to extract dependency names from `dependencies` and `devDependencies`.

## Context

The sync command needs to read a project's package.json to discover which libraries are used. We only extract the package names here - version resolution happens via the lockfile.

## Acceptance Criteria

- [ ] Parse package.json file from given path
- [ ] Extract all keys from `dependencies` object
- [ ] Extract all keys from `devDependencies` object
- [ ] Return combined list of package names
- [ ] Handle missing dependencies/devDependencies gracefully
- [ ] Return error for invalid JSON or missing file

## Technical Notes

```go
// internal/lockfile/package.go

type PackageJSON struct {
    Dependencies    map[string]string `json:"dependencies"`
    DevDependencies map[string]string `json:"devDependencies"`
}

func ParsePackageJSON(path string) ([]string, error)
```

**Input**: Path to package.json
**Output**: List of package names (e.g., `["svelte", "@sveltejs/kit", "vite"]`)

## Test Cases

- Valid package.json with both dependencies and devDependencies
- package.json with only dependencies
- package.json with only devDependencies
- package.json with neither (empty result)
- Invalid JSON
- File not found

## Dependencies

- None

## Labels

`sync`, `parser`

## Estimate

1-2 hours
