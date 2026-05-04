# Test Case 12: API Parameter Lookup

## Query
```
cookies.set options path domain
```

## Category
API Reference / Parameter Documentation

## Why This Test Matters
Developers frequently need to look up specific function parameters:
- What options does `cookies.set` accept?
- What's the default value for `path`?
- How do I set a cookie for a subdomain?

This tests whether the system can:
- Find parameter-level documentation
- Return API reference content (not just concepts)
- Handle dot notation in queries (`cookies.set`)

## Different From Test 02 (Conceptual Query)
Test 02 asks about concepts ("share state between components"). This test asks about specific API parameters. It requires reference documentation, not conceptual explanations.

## Expected Results
- `cookies.set` method signature
- `path` parameter (and why it's required in SvelteKit 2)
- `domain` parameter for subdomain cookies
- `httpOnly`, `secure`, `sameSite` options
- Code examples with options object

## Success Criteria
| Score | Criteria |
|-------|----------|
| 5/5 | Full cookies.set API with all options documented |
| 4/5 | cookies.set found with most options |
| 3/5 | General cookies documentation without parameter details |
| 2/5 | Only path requirement mentioned (migration note) |
| 1/5 | No cookies API documentation |

## Historical Performance
- Not yet tested

## Notes
SvelteKit 2 made `path` required for `cookies.set`. This is documented in the migration guide. A good result would include both the API reference AND the migration note explaining why.

## Solution Approaches Considered

### Implemented: Vocabulary-Based Term Preservation
Terms that exist in the indexed documentation are not spell-corrected, preserving
domain-specific terminology like "cookies", "path", "domain".

### Alternative: Term Co-occurrence Boosting
Score higher when multiple query terms appear together in the same document section.

```go
// func cooccurrence_boost(doc_terms []string, query_terms []string) float64 {
//     matches := 0
//     for _, qt := range query_terms {
//         for _, dt := range doc_terms {
//             if qt == dt {
//                 matches++
//                 break
//             }
//         }
//     }
//     // Exponential boost for multiple term matches
//     return math.Pow(1.2, float64(matches))
// }
```

### Alternative: Compound Term Detection
Preserve "cookies.set" as a single term during tokenization for exact API matching.

```go
// func tokenize_preserving_compounds(text string) []string {
//     // Detect dot notation: word.word
//     compound_regex := regexp.MustCompile(`\b\w+\.\w+\b`)
//     compounds := compound_regex.FindAllString(text, -1)
//     // Add both compound and individual parts to tokens
//     // "cookies.set" -> ["cookies.set", "cookies", "set"]
// }
```

### Alternative: API Reference Detection
Detect API-style queries and boost documents with method signatures.

```go
// func is_api_query(query string) bool {
//     // Contains dot notation or parameter-like terms
//     return strings.Contains(query, ".") ||
//            strings.Contains(query, "options") ||
//            strings.Contains(query, "parameter")
// }
```
