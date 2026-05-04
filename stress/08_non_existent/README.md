# Test Case 08: Non-Existent Feature

## Query
```
graphql integration
```

## Category
Graceful Degradation / Missing Content Handling

## Why This Test Matters
Not everything is documented. When users search for something that doesn't exist, the system should:
- Clearly indicate no strong matches were found
- NOT return irrelevant noise that wastes user time
- NOT mislead users into thinking the topic is documented

This tests the system's honesty and user experience for edge cases.

## Expected Results
**Ideal:** "No documentation found for: graphql integration"
**Acceptable:** "No strong matches" with minimal tangential results
**Unacceptable:** 7 irrelevant results (tsconfig, ISR, Styling, etc.)

## Success Criteria
| Score | Criteria |
|-------|----------|
| 5/5 | Clean "not found" message, no noise |
| 4/5 | "No strong matches" warning with minimal results |
| 3/5 | Warning present but still returns irrelevant noise |
| 2/5 | No warning, returns noise |
| 1/5 | Returns confident-looking irrelevant results |

## Historical Performance
- V1-V8: 3/5 (returned 7 noisy results)
- V9: 4/5 (added "No strong matches" warning)
- V10: 4/5 (warning retained)
- V11: 5/5 (clean "not found", no noise)

## Notes
This test drove significant improvements:
1. V9: Added confidence messaging
2. V11: Implemented minimum similarity threshold to filter noise

The key insight: showing low-confidence noise is worse than showing nothing.
