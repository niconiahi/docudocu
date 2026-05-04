# [DOCU-020] Search: Context Formatter

## Summary

Format search results into LLM-ready context with citations.

## Context

The final output must be formatted for injection into LLM prompts, with clear provenance for each chunk.

## Acceptance Criteria

- [ ] Format each chunk with heading_path and citation
- [ ] Include code blocks properly fenced
- [ ] Respect max_tokens limit
- [ ] Truncate gracefully if over limit
- [ ] Return both formatted string and structured results

## Output Format

```markdown
## $state (Svelte > Reactivity)
Source: /docs/svelte/reactivity#state

`$state` creates reactive state in Svelte 5...

```svelte
<script>
  let count = $state(0);
</script>
```

---

## Deep state (Svelte > Reactivity > $state)
Source: /docs/svelte/reactivity#deep-state

If `$state` is used with an array or object...
```

## Technical Notes

```go
type FormatConfig struct {
    MaxTokens        int  // 2000
    IncludeCitation  bool // true
    IncludeScores    bool // false (debug only)
}

func format_context(results []SearchResult, config FormatConfig) string
func format_context_structured(results []SearchResult, config FormatConfig) ContextResponse

type ContextResponse struct {
    Context      string
    Query        string
    Source       string
    ResultCount  int
    Truncated    bool
}
```

## Sub-tasks

- [ ] Implement chunk formatting with citations
- [ ] Implement token counting
- [ ] Implement truncation logic
- [ ] Implement structured response
- [ ] Add unit tests

## Dependencies

- None (pure formatting)

## Labels

`search`, `formatting`

## Estimate

2 hours
