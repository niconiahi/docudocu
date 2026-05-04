# Test Case 18: Niche Feature Retrieval

## Query
```
snapshot restore form state
```

## Category
Long-Tail / Uncommon Feature Lookup

## Why This Test Matters
Not all documentation is equally popular. Some features are:
- Rarely searched but important when needed
- Documented but not frequently accessed
- Specific to certain use cases

The SvelteKit snapshot feature preserves ephemeral DOM state (like form inputs, scroll position) across navigations. This tests whether the system can:
- Find less common documentation
- Handle specific use-case queries
- Not just return popular/common results

## Different From All Previous Tests
Previous tests use common terms (state, store, load, error). This test uses a specific, less common feature name. It tests the long tail of documentation coverage.

## Expected Results
- Snapshot API documentation
- `snapshot` export from `+page.svelte`
- `capture` and `restore` functions
- Form state preservation examples
- Scroll position restoration

## Success Criteria
| Score | Criteria |
|-------|----------|
| 5/5 | Snapshot documentation with capture/restore API |
| 4/5 | Snapshot found but limited detail |
| 3/5 | Generic form/state docs, snapshot not found |
| 2/5 | Only "state" matched, form/snapshot missing |
| 1/5 | No relevant results |

## Historical Performance
- Not yet tested

## Notes
If this test fails, it might indicate:
- Niche features have lower index weight
- Less common docs aren't being retrieved
- Need to ensure equal coverage across all documentation

The snapshot feature is real and documented - it's just not as commonly searched as stores, load functions, or routing.

## Solution Approaches Considered

### Current: Hybrid Search with Vocabulary Preservation
The combination of BM25 and semantic embeddings helps find niche features.
Vocabulary-based preprocessing preserves domain-specific terms like "snapshot",
"capture", "restore" without spell-correction.

### Alternative: Context Disambiguation
When multiple concepts share a name, use surrounding query terms to disambiguate.

```go
// func disambiguate_by_context(results []Result, query_terms []string) []Result {
//     // "form state" + "snapshot" -> prefer SvelteKit snapshots
//     // "reactive" + "snapshot" -> prefer $state.snapshot
//     context_scores := make(map[string]float64)
//     for _, result := range results {
//         overlap := count_term_overlap(result.Content, query_terms)
//         context_scores[result.ID] = float64(overlap)
//     }
//     // Re-rank based on context overlap
//     sort.Slice(results, func(i, j int) bool {
//         return context_scores[results[i].ID] > context_scores[results[j].ID]
//     })
//     return results
// }
```

### Alternative: Feature vs API Reference Classification
Distinguish between feature explanations and API references.

```go
// func classify_doc_type(content string) DocType {
//     // API references have: function signatures, parameter lists
//     // Feature docs have: explanations, examples, use cases
//     if has_function_signature(content) {
//         return DOC_TYPE_API_REFERENCE
//     }
//     return DOC_TYPE_FEATURE_EXPLANATION
// }
```

### Alternative: Term Proximity in Document
Score higher when query terms appear close together in the document.

```go
// func proximity_score(doc string, terms []string) float64 {
//     positions := find_term_positions(doc, terms)
//     // Calculate average distance between term occurrences
//     // Closer = higher score
//     return 1.0 / (1.0 + average_distance(positions))
// }
```
