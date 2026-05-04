# Test Case 05: Troubleshooting Query

## Query
```
load function running twice
```

## Category
Debugging / Problem-Solving Intent

## Why This Test Matters
Developers often search when something unexpected happens. They describe the symptom, not the solution. This tests whether the system can:
- Recognize troubleshooting intent
- Map symptoms to explanations
- Return "why does X happen" documentation

## Expected Results
- "When does which load function run?" - explains timing
- "When do load functions rerun?" - explains rerun conditions
- Dependency tracking explanation
- Server vs universal load differences

## Success Criteria
| Score | Criteria |
|-------|----------|
| 5/5 | Top results directly explain load rerun behavior |
| 4/5 | Explanation present but not top result |
| 3/5 | General load docs without rerun specifics |
| 2/5 | Unrelated load content |
| 1/5 | No load function documentation |

## Historical Performance
- V1-V11: Consistently 5/5

## Notes
This is a symptom-based query. The user is experiencing a problem ("running twice") and needs to understand why. Different from API lookup - this requires understanding the user's debugging intent.
