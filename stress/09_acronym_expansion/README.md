# Test Case 09: Acronym Expansion

## Query
```
SSR CSR hydration
```

## Category
Acronym Recognition / Term Expansion

## Why This Test Matters
Developers commonly use acronyms:
- SSR = Server-Side Rendering
- CSR = Client-Side Rendering
- SPA = Single Page Application
- HMR = Hot Module Replacement

Documentation often uses full terms, but developers search with acronyms. This tests whether the system can:
- Recognize common web development acronyms
- Map acronyms to their expanded forms
- Return relevant results despite term mismatch

## Different From Test 01 (Typo Tolerance)
Test 01 handles misspellings of correct words. This test handles correct abbreviations that need expansion. "SSR" is not a typo - it's a valid acronym that needs semantic mapping.

## Expected Results
- Server-side rendering documentation
- Client-side rendering / `csr` page option
- Hydration process explanation
- Page options (`ssr`, `csr` exports)

## Success Criteria
| Score | Criteria |
|-------|----------|
| 5/5 | All three concepts covered with relevant docs |
| 4/5 | 2/3 concepts covered well |
| 3/5 | Only hydration (literal match), SSR/CSR missing |
| 2/5 | Tangential results |
| 1/5 | No relevant results |

## Historical Performance
- Not yet tested

## Notes
If the system only matches "hydration" (literal) but misses SSR/CSR (acronyms), it indicates acronym expansion is needed in the indexing or query processing pipeline.
