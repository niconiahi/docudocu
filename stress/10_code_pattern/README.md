# Test Case 10: Code Pattern Search

## Query
```
$effect(() => { })
```

## Category
Code Snippet Matching

## Why This Test Matters
Developers often:
- Copy code from their editor and paste into search
- Search for syntax patterns they've seen
- Look up unfamiliar code they encountered

This tests whether the system can:
- Parse and understand code patterns
- Match code to documentation examples
- Handle special characters in queries (`$`, `()`, `=>`, `{}`)

## Different From All Previous Tests
Previous tests use natural language or keywords. This test uses actual code syntax. The system must recognize that `$effect(() => { })` is asking about the `$effect` rune with a callback pattern.

## Expected Results
- `$effect` rune documentation
- Code examples showing the callback pattern
- Side effects explanation
- Cleanup function documentation

## Success Criteria
| Score | Criteria |
|-------|----------|
| 5/5 | $effect documentation with matching code examples |
| 4/5 | $effect docs found but examples don't match pattern |
| 3/5 | Generic runes docs, $effect not specific |
| 2/5 | Partial match (only "$" or "effect" matched) |
| 1/5 | Query parsing failed, no results |

## Historical Performance
- Not yet tested

## Notes
This is potentially challenging because:
1. Special characters may be stripped or mishandled
2. The `$` prefix is significant in Svelte
3. Arrow function syntax needs to be recognized as a pattern, not literal text
