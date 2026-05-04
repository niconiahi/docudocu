# [DOCU-031] Search Quality: 90% → 100% (All Tests 5/5)

## Summary

Implement four techniques to bring all stress tests from current scores (3-4/5) to 5/5, achieving 100% search quality.

## Context

Stress test report v8 shows stable 90% (36/40) for 5 consecutive versions. Three tests are not at 5/5:

| Test | Current | Problem |
|------|---------|---------|
| 3. Runes (`$state $derived runes`) | 4/5 | $derived bias - $state results buried |
| 4. Store (`store`) | 4/5 | Tangential result (Hydration) appears |
| 8. Non-existent (`graphql integration`) | 3/5 | Returns 9 results, 6 are noise, no "not found" signal |

## Acceptance Criteria

- [ ] Test 3 (Runes): 5/5 - balanced results for multi-term queries
- [ ] Test 4 (Store): 5/5 - no tangential results in top 7
- [ ] Test 8 (Non-existent): 5/5 - clear indication when topic isn't documented
- [ ] All existing tests remain at 5/5 (no regressions)
- [ ] Integration tests updated to verify new behavior

## Technical Notes

### Technique 1: Vocabulary Coverage Check

**Purpose:** Detect when query terms don't exist in indexed content (Test 8 → 5/5)

**Implementation:**

```go
// internal/search/bm25.go

// CheckTerms returns which query terms exist in the BM25 vocabulary
func (index *BM25Index) CheckTerms(terms []string) map[string]bool {
    coverage := make(map[string]bool)
    for _, term := range terms {
        _, exists := index.doc_freq[strings.ToLower(term)]
        coverage[term] = exists
    }
    return coverage
}
```

**Usage in search:**

```go
// Before searching, check coverage
terms := tokenize(query)
coverage := bm25_index.CheckTerms(terms)

missing_terms := []string{}
for term, exists := range coverage {
    if !exists {
        missing_terms = append(missing_terms, term)
    }
}

if len(missing_terms) > 0 {
    // Add to response: "No documentation found for: graphql"
    // Or filter results to only show matches for existing terms
}
```

**Why it works:** "graphql" doesn't exist in Svelte docs. We can definitively tell the user instead of returning noise.

---

### Technique 2: Score Threshold + Gap Detection

**Purpose:** Filter low-quality results and detect score cliffs (Test 8 → 5/5)

**Implementation:**

```go
// internal/search/hybrid.go

const (
    MIN_RESULT_SCORE     = 0.20  // Absolute minimum score
    SCORE_GAP_THRESHOLD  = 0.50  // Cut if score drops >50%
)

// FilterByQuality removes low-quality results and detects score gaps
func FilterByQuality(results []SearchResult) []SearchResult {
    if len(results) == 0 {
        return results
    }

    filtered := []SearchResult{}

    for i, r := range results {
        // Skip if below absolute minimum
        if r.Score < MIN_RESULT_SCORE {
            continue
        }

        // Detect score gap (cliff detection)
        if i > 0 && len(filtered) > 0 {
            prev_score := filtered[len(filtered)-1].Score
            if r.Score < prev_score * SCORE_GAP_THRESHOLD {
                // Score dropped >50%, stop here
                break
            }
        }

        filtered = append(filtered, r)
    }

    return filtered
}
```

**Why it works:** Test 8 results #6-9 (Edge, ISR, testing) have significantly lower scores than #1-5. Gap detection cuts them off.

---

### Technique 3: Term-Balanced Ranking

**Purpose:** Ensure multi-term queries get fair representation from each term (Test 3 → 5/5)

**Implementation:**

```go
// internal/search/hybrid.go

// BalancedSearch ensures each query term is represented in results
func (searcher *HybridSearcher) BalancedSearch(
    ctx context.Context,
    query string,
    query_embedding []float32,
    top_k int,
    alpha float64,
) ([]SearchResult, error) {
    terms := tokenize_query(query)

    // If single term or 2 terms, use standard search
    if len(terms) <= 2 {
        return searcher.Search(query, query_embedding, top_k, alpha)
    }

    // Multi-term: search each term separately
    term_results := make(map[string][]SearchResult)
    for _, term := range terms {
        // Generate embedding for individual term
        term_embedding, err := searcher.embedder.Embed(ctx, term)
        if err != nil {
            continue
        }

        results, err := searcher.Search(term, term_embedding, top_k, alpha)
        if err != nil {
            continue
        }
        term_results[term] = results
    }

    // Interleave: round-robin from each term's results
    balanced := interleave_results(term_results, top_k)

    // Re-score and sort by original combined score
    return dedupe_and_sort(balanced), nil
}

// interleave_results takes top results from each term in round-robin fashion
func interleave_results(term_results map[string][]SearchResult, top_k int) []SearchResult {
    result := []SearchResult{}
    indices := make(map[string]int)

    for len(result) < top_k {
        added := false
        for term, results := range term_results {
            idx := indices[term]
            if idx < len(results) {
                result = append(result, results[idx])
                indices[term] = idx + 1
                added = true
            }
        }
        if !added {
            break // All terms exhausted
        }
    }

    return result
}
```

**Why it works:** For "$state $derived runes", we get top results for each term separately, then interleave. $state docs appear alongside $derived docs, not buried.

---

### Technique 4: Title/Heading Boost

**Purpose:** Prioritize results where query appears in title (Test 4 → 5/5)

**Implementation:**

```go
// internal/search/hybrid.go

const TITLE_BOOST_FACTOR = 1.5

// ApplyTitleBoost increases score for results with query terms in title
func ApplyTitleBoost(results []SearchResult, query_terms []string) []SearchResult {
    for i := range results {
        title_lower := strings.ToLower(results[i].Title)

        for _, term := range query_terms {
            term_lower := strings.ToLower(term)
            if strings.Contains(title_lower, term_lower) {
                results[i].Score *= TITLE_BOOST_FACTOR
                break // Only boost once per result
            }
        }
    }

    // Re-sort by boosted scores
    sort.Slice(results, func(i, j int) bool {
        return results[i].Score > results[j].Score
    })

    return results
}
```

**Why it works:** For "store" query:
- "svelte/store module" → title contains "store" → boosted
- "Store contract" → title contains "store" → boosted
- "Hydration" → title doesn't contain "store" → stays low

---

### Search Pipeline Integration

Update `SearchQuery` method to use all techniques:

```go
func (searcher *HybridSearcher) SearchQuery(
    ctx context.Context,
    query string,
    top_k int,
    alpha float64,
) ([]SearchResult, SearchMetadata, error) {
    // Step 1: Preprocess query (typo correction)
    corrected_query := PreprocessQuery(query)

    // Step 2: Check vocabulary coverage
    terms := tokenize_query(corrected_query)
    coverage := searcher.bm25.CheckTerms(terms)

    missing_terms := []string{}
    for term, exists := range coverage {
        if !exists {
            missing_terms = append(missing_terms, term)
        }
    }

    // Step 3: Generate embedding
    query_embedding, err := searcher.embedder.Embed(ctx, corrected_query)
    if err != nil {
        return nil, SearchMetadata{}, err
    }

    // Step 4: Use balanced search for multi-term queries
    var results []SearchResult
    if len(terms) > 2 {
        results, err = searcher.BalancedSearch(ctx, corrected_query, query_embedding, top_k*2, alpha)
    } else {
        results, err = searcher.Search(corrected_query, query_embedding, top_k*2, alpha)
    }
    if err != nil {
        return nil, SearchMetadata{}, err
    }

    // Step 5: Apply title boost
    results = ApplyTitleBoost(results, terms)

    // Step 6: Filter by quality (score threshold + gap detection)
    results = FilterByQuality(results)

    // Step 7: Limit to top_k
    if len(results) > top_k {
        results = results[:top_k]
    }

    // Return with metadata about missing terms
    metadata := SearchMetadata{
        MissingTerms: missing_terms,
        Confidence:   calculate_confidence(results),
    }

    return results, metadata, nil
}

type SearchMetadata struct {
    MissingTerms []string  // Terms not found in vocabulary
    Confidence   string    // "high", "medium", "low"
}

func calculate_confidence(results []SearchResult) string {
    if len(results) == 0 {
        return "none"
    }
    top_score := results[0].Score
    if top_score >= 0.5 {
        return "high"
    } else if top_score >= 0.3 {
        return "medium"
    }
    return "low"
}
```

---

### MCP Response Enhancement

Update MCP tool response to include metadata:

```go
// internal/mcp/tools.go

func format_search_response(results []search.SearchResult, metadata search.SearchMetadata) string {
    var sb strings.Builder

    // Add warning for missing terms
    if len(metadata.MissingTerms) > 0 {
        sb.WriteString(fmt.Sprintf(
            "Note: No documentation found for: %s\n\n",
            strings.Join(metadata.MissingTerms, ", "),
        ))
    }

    // Add confidence indicator for low confidence
    if metadata.Confidence == "low" {
        sb.WriteString("Note: These results may not directly answer your query.\n\n")
    }

    // Format results as before
    for _, r := range results {
        sb.WriteString(format_result(r))
    }

    return sb.String()
}
```

## Sub-tasks

### Phase 1: Vocabulary Coverage + Score Filtering (Test 8)
- [ ] Add `CheckTerms` method to BM25Index
- [ ] Add `FilterByQuality` with score threshold + gap detection
- [ ] Add `SearchMetadata` struct with `MissingTerms` and `Confidence`
- [ ] Update `SearchQuery` to return metadata
- [ ] Update MCP response formatter to show missing terms warning
- [ ] Add unit tests for vocabulary check
- [ ] Add unit tests for score filtering

### Phase 2: Term-Balanced Ranking (Test 3)
- [ ] Add `BalancedSearch` method
- [ ] Add `interleave_results` helper
- [ ] Integrate into `SearchQuery` for multi-term queries
- [ ] Add unit tests for balanced ranking

### Phase 3: Title Boost (Test 4)
- [ ] Add `ApplyTitleBoost` function
- [ ] Integrate into search pipeline after initial results
- [ ] Add unit tests for title boost

### Phase 4: Integration Tests
- [ ] Update stress tests to verify new behavior
- [ ] Add test for vocabulary coverage warning
- [ ] Add test for score gap detection
- [ ] Add test for balanced multi-term results
- [ ] Run full stress test suite, verify 40/40 (100%)

## Test Verification

After implementation, run stress tests and verify:

```bash
mage test:integration TestTypoTolerance       # Should remain 5/5
mage test:integration TestConceptualQuery     # Should remain 5/5
mage test:integration TestMultiTermBalance    # Should improve to 5/5
mage test:integration TestAmbiguousTerm       # Should improve to 5/5
mage test:integration TestTroubleshooting     # Should remain 5/5
mage test:integration TestComparison          # Should remain 5/5
mage test:integration TestCrossCutting        # Should remain 5/5
mage test:integration TestNonexistentFeature  # Should improve to 5/5
```

## Expected Outcomes

| Test | Before | After | Technique Used |
|------|--------|-------|----------------|
| 3. Runes | 4/5 | 5/5 | Term-balanced ranking |
| 4. Store | 4/5 | 5/5 | Title boost |
| 8. Non-existent | 3/5 | 5/5 | Vocabulary check + score filtering |

**Final Score: 40/40 (100%)**

## Labels

`search`, `quality`, `enhancement`

## Estimate

6-8 hours

## Dependencies

- DOCU-018 (Hybrid Search) - must be complete
- Hunspell integration - must be working (for PreprocessQuery)
