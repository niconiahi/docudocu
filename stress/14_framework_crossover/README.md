# Test Case 14: Framework Crossover (React → Svelte)

## Query
```
useEffect equivalent
```

## Category
Cross-Framework Translation

## Why This Test Matters
Many Svelte developers come from React (or Vue, Angular). They naturally search using familiar terminology:
- "useEffect equivalent" (React → Svelte)
- "computed property" (Vue → Svelte)
- "ngOnInit equivalent" (Angular → Svelte)

This tests whether the system can:
- Recognize terms from other frameworks
- Map them to Svelte equivalents
- Bridge the vocabulary gap

## Different From Test 08 (Non-Existent)
Test 08 searches for something that truly doesn't exist (GraphQL integration). This test searches for something that DOES exist (`$effect`) but uses the wrong framework's terminology (`useEffect`).

## Expected Results
- `$effect` rune documentation
- Side effects explanation
- Possibly: explicit React comparison (if docs mention it)
- Cleanup functions (similar to useEffect cleanup)

## Success Criteria
| Score | Criteria |
|-------|----------|
| 5/5 | $effect documentation returned, possibly with React mention |
| 4/5 | $effect found but no clear "this is the equivalent" signal |
| 3/5 | Generic side effects docs |
| 2/5 | "No results" or unrelated content |
| 1/5 | Returns React-specific content (wrong framework) |

## Historical Performance
- Not yet tested

## Notes
This is a vocabulary translation problem. The semantic similarity between "useEffect" and "$effect" may or may not be captured by the embedding model, depending on its training data.

If this test fails, it might indicate a need for:
- Synonym mapping (useEffect → $effect)
- Cross-framework glossary in documentation
- Query expansion with framework equivalents
