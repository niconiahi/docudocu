# Test Case 15: Partial Term Matching

## Query
```
preload data before navigation
```

## Category
Partial Term / Natural Description Matching

## Why This Test Matters
Users don't always know exact API names:
- "preload data" instead of `preloadData`
- "go to page" instead of `goto`
- "invalidate cache" instead of `invalidate`

They describe what they want in natural terms. This tests whether the system can:
- Match partial/approximate terms to exact API names
- Understand intent despite inexact terminology
- Find the right function from a description

## Different From Test 01 (Typo Tolerance)
Test 01 handles misspellings ("rective" → "reactive"). This test handles correct words that don't match the exact API name ("preload data" → `preloadData`). The words are spelled correctly but aren't the exact identifier.

## Expected Results
- `preloadData` function from `$app/navigation`
- Data preloading patterns
- `data-sveltekit-preload-data` attribute
- Navigation lifecycle documentation

## Success Criteria
| Score | Criteria |
|-------|----------|
| 5/5 | preloadData API documentation as top result |
| 4/5 | preloadData found in top 3 |
| 3/5 | General preloading docs without specific function |
| 2/5 | Only "navigation" matched, preloading missing |
| 1/5 | No relevant results |

## Historical Performance
- Not yet tested

## Notes
The key challenge: "preload data" is two words, but the API is `preloadData` (camelCase, one word). The system needs to:
1. Recognize the conceptual match
2. Handle the word boundary difference
3. Return the specific API documentation
