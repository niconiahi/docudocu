# Test Case 17: Constraint Query

## Query
```
render page without javascript disabled
```

## Category
Constraint Understanding / Negation

## Why This Test Matters
Users often express requirements as constraints:
- "without JavaScript" → SSR/prerendering needed
- "without server" → static adapter
- "without build step" → CDN usage

The word "without" signals a constraint. This tests whether the system can:
- Understand negation/constraint language
- Map constraints to solutions
- Find documentation for no-JS rendering

## Different From Test 06 (Comparison)
Test 06 compares two options ("X vs Y"). This test expresses a requirement through exclusion ("without X"). The user isn't comparing; they're constraining.

## Expected Results
- Prerendering documentation
- `csr = false` page option
- SSR explanation
- Static site generation
- Graceful degradation patterns

## Success Criteria
| Score | Criteria |
|-------|----------|
| 5/5 | Prerendering + csr=false + SSR docs explaining no-JS rendering |
| 4/5 | SSR/prerendering covered but csr option missing |
| 3/5 | General rendering docs without no-JS specifics |
| 2/5 | JavaScript-related docs that don't address the constraint |
| 1/5 | No relevant results |

## Historical Performance
- Not yet tested

## Notes
This tests semantic understanding of negation. The system must understand:
- "without javascript" = need server rendering
- "disabled" = JavaScript won't run
- Therefore: prerender or SSR-only solutions

The word "disabled" might confuse simpler systems into searching for accessibility/disabled attribute documentation.

## Solution Approaches Considered

### Current: Hybrid Search (BM25 + Embeddings)
The combination of BM25 (keyword matching) and semantic embeddings helps find
related concepts. "render page without javascript" semantically relates to
SSR/prerendering documentation even without exact keyword matches.

### Alternative: Negation/Constraint Detection
Detect constraint language and boost related solutions.

```go
// var constraint_indicators = []string{"without", "disabled", "no", "prevent", "block"}
//
// func detect_constraint(query string) bool {
//     for _, indicator := range constraint_indicators {
//         if strings.Contains(strings.ToLower(query), indicator) {
//             return true
//         }
//     }
//     return false
// }
```

### Alternative: Semantic Expansion
Use embeddings to find semantically related terms before BM25 search.

```go
// func expand_semantic_terms(query string, embedder Embedder) []string {
//     // "without javascript" -> related concepts
//     // Could return: ["ssr", "prerender", "csr=false", "server-side"]
//     query_embedding := embedder.Embed(query)
//     return find_related_terms(query_embedding, vocabulary_embeddings)
// }
```

### Alternative: Cross-Reference Page Options
When rendering-related terms are detected, automatically include page options docs.

```go
// var rendering_terms = map[string][]string{
//     "javascript": {"ssr", "csr", "prerender"},
//     "server":     {"ssr", "adapter"},
//     "static":     {"prerender", "adapter-static"},
// }
```
