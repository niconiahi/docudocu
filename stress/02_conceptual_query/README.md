# Test Case 02: Conceptual Query

## Query
```
share state between components
```

## Category
Semantic Understanding / Conceptual Mapping

## Why This Test Matters
Users often search with concepts rather than API names. They don't know the exact function name - they know what they want to achieve. This tests whether the system can:
- Understand the intent behind natural language
- Map concepts to multiple relevant APIs
- Return comprehensive coverage of a topic

## Expected Results
- Context API (`setContext`/`getContext`)
- Stores (`svelte/store`)
- Module-level state
- Props passing
- Server-side state warnings
- URL state (`$page.url`)

## Success Criteria
| Score | Criteria |
|-------|----------|
| 5/5 | All major state-sharing patterns covered |
| 4/5 | 3-4 patterns covered |
| 3/5 | Only 1-2 patterns, missing important ones |
| 2/5 | Tangential results about "state" or "components" |
| 1/5 | Completely unrelated results |

## Historical Performance
- V1-V11: Consistently 5/5

## Notes
This query has no exact match in documentation headings - it requires semantic understanding to map "share state between components" to Context API, stores, etc.
