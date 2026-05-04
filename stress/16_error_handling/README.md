# Test Case 16: Error Handling Lookup

## Query
```
500 error handle server
```

## Category
Error Handling / Error Codes

## Why This Test Matters
Developers often search when errors occur:
- "500 error" - server crashed, how to handle?
- "404 page" - how to customize?
- "error boundary" - how to catch errors?

This tests whether the system can:
- Recognize error code queries
- Find error handling documentation
- Return practical solutions (hooks, error pages)

## Different From Test 05 (Troubleshooting)
Test 05 asks "why does X happen" (diagnostic). This test asks "how do I handle X" (solution-oriented). The user knows there's an error; they need to handle it gracefully.

## Expected Results
- `handleError` hook documentation
- `+error.svelte` page creation
- `error` helper function
- Server hooks for error handling
- Error object structure

## Success Criteria
| Score | Criteria |
|-------|----------|
| 5/5 | handleError hook + error page docs + practical examples |
| 4/5 | Error handling covered but missing one component |
| 3/5 | Only +error.svelte or only hooks, not both |
| 2/5 | Generic error mentions without handling guidance |
| 1/5 | No error handling documentation |

## Historical Performance
- Not yet tested

## Notes
Good results should cover the full error handling stack:
1. `handleError` hook (catch and log)
2. `+error.svelte` (display to user)
3. `error()` helper (throw errors)
4. HTTP status codes
