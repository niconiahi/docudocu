# Test Case 04: Ambiguous Term Disambiguation

## Query
```
store
```

## Category
Domain-Specific Disambiguation

## Why This Test Matters
The word "store" has multiple meanings:
- Svelte stores (writable, readable, derived)
- localStorage/sessionStorage
- IndexedDB
- E-commerce stores
- Data stores (databases)

The system must understand the documentation domain (Svelte) and prioritize Svelte-specific meanings. This tests whether the system can:
- Disambiguate within the correct domain
- Not confuse with browser storage APIs
- Return comprehensive store documentation

## Expected Results
- `svelte/store` module documentation
- Store contract explanation
- `writable`, `readable`, `derived` stores
- `readonly` helper
- Context usage with stores

## Success Criteria
| Score | Criteria |
|-------|----------|
| 5/5 | All results about Svelte stores, no confusion |
| 4/5 | Mostly Svelte stores, 1 tangential result |
| 3/5 | Mixed results, some localStorage/other confusion |
| 2/5 | Mostly wrong type of "store" |
| 1/5 | No Svelte store results |

## Historical Performance
- V1-V9: 4/5 (Hydration tangential result)
- V10+: 5/5 (noise removed)

## Notes
The "Hydration" result in earlier versions was tangential - it mentioned "store" in context of state storage during hydration, but wasn't about Svelte stores.
