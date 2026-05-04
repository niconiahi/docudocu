# Test Case 13: Migration Syntax

## Query
```
on:click onclick svelte 5
```

## Category
Version Migration / Syntax Changes

## Why This Test Matters
Svelte 5 introduced significant syntax changes:
- `on:click` → `onclick`
- `$:` → `$derived` / `$effect`
- `let` → `$state`

Many developers are migrating from Svelte 4. They need to understand what changed and how to update their code. This tests whether the system can:
- Find migration-specific documentation
- Explain syntax differences between versions
- Provide before/after examples

## Different From Test 03 (Multi-Term Balance)
Test 03 focuses on runes (`$state`, `$derived`). This test focuses on event handler syntax changes, which are a different category of breaking changes in Svelte 5.

## Expected Results
- Svelte 5 migration guide
- Event handler syntax change explanation
- Before/after code examples
- `on:` directive deprecation notes

## Success Criteria
| Score | Criteria |
|-------|----------|
| 5/5 | Migration guide with clear on:click → onclick explanation |
| 4/5 | Event syntax documented but not in migration context |
| 3/5 | Generic Svelte 5 docs without event specifics |
| 2/5 | Only one syntax documented (old OR new) |
| 1/5 | No relevant results |

## Historical Performance
- Not yet tested

## Notes
The migration guide section "Event handlers" should be the primary result. This tests whether version-specific documentation is retrievable when users mention version numbers.
