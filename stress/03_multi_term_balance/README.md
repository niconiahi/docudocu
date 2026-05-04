# Test Case 03: Multi-Term Balance

## Query
```
$state $derived runes
```

## Category
Multi-Term Query Handling

## Why This Test Matters
When users search for multiple terms, results should balance coverage across all terms - not just favor one. This tests whether the system can:
- Give equal weight to each query term
- Return documentation for both `$state` AND `$derived`
- Include overview documentation ("runes")

## Expected Results
- `$state` documentation
- `$derived` documentation
- `$derived.by` (advanced usage)
- Runes overview/introduction
- Migration guides (Svelte 4 → 5)

## Success Criteria
| Score | Criteria |
|-------|----------|
| 5/5 | Direct docs for both $state and $derived, plus runes overview |
| 4/5 | One rune dominates but other is present |
| 3/5 | Only one rune covered, other missing |
| 2/5 | Generic reactivity results, no specific rune docs |
| 1/5 | Unrelated results |

## Historical Performance
- V1-V9: 4/5 ($derived bias, $state missing from direct results)
- V10+: 5/5 (fixed with direct $state documentation)

## Notes
Early versions showed $derived bias - results 1-3 were all about $derived. Fixed by improving multi-term balancing in the search algorithm.
