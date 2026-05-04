# Test Case 06: Comparison Query

## Query
```
difference page.js page.server.js
```

## Category
Comparison Intent Recognition

## Why This Test Matters
Users frequently want to understand differences between similar concepts. The word "difference" signals comparison intent. This tests whether the system can:
- Recognize comparison queries
- Find documentation that contrasts the two items
- Return the most relevant comparison section

## Expected Results
- "Universal vs server" comparison section
- Input differences (what each receives)
- When to use which
- `+page.js` documentation
- `+page.server.js` documentation

## Success Criteria
| Score | Criteria |
|-------|----------|
| 5/5 | Top result is the direct comparison section |
| 4/5 | Comparison present in top 3 |
| 3/5 | Both files documented separately, no comparison |
| 2/5 | Only one file documented |
| 1/5 | Unrelated results |

## Historical Performance
- V1-V11: Consistently 5/5

## Notes
The documentation has a dedicated "Universal vs server" section that directly addresses this comparison. The system correctly identifies and returns it.
