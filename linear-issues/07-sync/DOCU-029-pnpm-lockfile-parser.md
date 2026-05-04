# [DOCU-029] PNPM Lockfile Parser

## Summary

Parse pnpm-lock.yaml to extract pinned versions for specific packages.

## Context

After discovering dependencies from package.json, we need to look up their exact pinned versions in the lockfile. PNPM uses YAML format with package entries like:

```yaml
svelte@5.48.5:
  resolution: {integrity: sha512-...}
  engines: {node: '>=18'}

'@sveltejs/kit@2.15.0':
  resolution: {integrity: sha512-...}
```

## Acceptance Criteria

- [ ] Parse pnpm-lock.yaml from given path
- [ ] Extract version for a given package name
- [ ] Handle scoped packages (`@sveltejs/kit`)
- [ ] Handle quoted keys in YAML
- [ ] Return error if package not found in lockfile
- [ ] Return error for invalid YAML or missing file

## Technical Notes

```go
// internal/lockfile/pnpm.go

func ParsePnpmLock(path string) (*PnpmLock, error)

func (lock *PnpmLock) GetVersion(package_name string) (string, error)
```

**Lockfile format**: Keys are `package@version` (e.g., `svelte@5.48.5`, `'@sveltejs/kit@2.15.0'`)

**Parsing approach**:
- Use YAML parser
- Iterate keys, match package name prefix
- Extract version from key (split on last `@`)

## Test Cases

- Simple package: `svelte@5.48.5`
- Scoped package: `@sveltejs/kit@2.15.0`
- Package not in lockfile
- Invalid YAML
- File not found

## Dependencies

- DOCU-028 (provides package names to look up)

## Labels

`sync`, `parser`, `pnpm`

## Estimate

2-3 hours
