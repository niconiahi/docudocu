# Test Case 07: Cross-Cutting Concern

## Query
```
authentication session cookies
```

## Category
Multi-Topic Synthesis

## Why This Test Matters
Some topics span multiple documentation sections. Authentication involves:
- Auth patterns (sessions vs tokens)
- Cookies API
- Hooks (handle, handleFetch)
- Form actions (login)
- Server-side considerations

This tests whether the system can:
- Synthesize results from multiple sections
- Cover all aspects of a cross-cutting concern
- Not just match one keyword and ignore others

## Expected Results
- Sessions vs tokens comparison
- Cookies API (`cookies.get`, `cookies.set`)
- Cookie path requirements
- Login form action examples
- Server hooks for auth

## Success Criteria
| Score | Criteria |
|-------|----------|
| 5/5 | Results cover auth patterns, cookies API, and practical examples |
| 4/5 | Good coverage but missing one aspect |
| 3/5 | Only one topic covered well |
| 2/5 | Scattered, incoherent results |
| 1/5 | No relevant authentication content |

## Historical Performance
- V1-V11: Consistently 5/5

## Notes
The system correctly indicates when specific terms aren't found ("No documentation found for: authenticate") while still returning results for related terms (session, cookies).
