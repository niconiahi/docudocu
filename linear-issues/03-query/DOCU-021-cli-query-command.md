# [DOCU-021] CLI: `docudocu <source> query` Command

## Summary

Implement `docudocu svelte query "..."` and `docudocu svelte-kit query "..."` commands.

## Context

This is the main search interface for CLI users. It must work fully offline.

## Acceptance Criteria

- [ ] Command: `docudocu <source> query "<question>"`
- [ ] Protected by license gate
- [ ] Runs hybrid search
- [ ] Deduplicates results
- [ ] Formats and displays results
- [ ] Options: `--top-k`, `--raw` (JSON output)
- [ ] Error if no index exists

## CLI UX

```
$ docudocu svelte query "how does \$state work"

Found 5 results for "how does $state work"

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

## $state (Svelte > Reactivity)
Score: 0.92 | Source: /docs/svelte/reactivity#state

`$state` creates reactive state. Unlike Svelte 4's `let` declarations,
`$state` works anywhere including `.svelte.js` files...

```svelte
<script>
  let count = $state(0);
</script>
```

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

## Deep state (Svelte > Reactivity > $state)
Score: 0.87 | Source: /docs/svelte/reactivity#deep-state

...

```

### Raw JSON Output

```
$ docudocu svelte query "hooks" --raw

{
  "query": "hooks",
  "source": "svelte",
  "results": [
    {
      "heading_path": ["Hooks"],
      "anchor": "#hooks",
      "content": "...",
      "score": 0.89
    }
  ]
}
```

### Error: No Index

```
$ docudocu svelte query "test"

✗ No index found for Svelte

  Run 'docudocu svelte index' to build the search index.
```

## Technical Notes

```go
func query_action(source_id string) cli.ActionFunc {
    return func(c *cli.Context) error {
        query := c.Args().First()
        top_k := c.Int("top-k")
        raw := c.Bool("raw")
        
        results, err := engine.search(ctx, SearchRequest{
            Query:    query,
            SourceID: source_id,
            TopK:     top_k,
        })
        
        if raw {
            return print_json(results)
        }
        return print_formatted(results)
    }
}
```

## Dependencies

- DOCU-004 (protected command wrapper)
- DOCU-018 (hybrid search engine)
- DOCU-019 (result deduplication)
- DOCU-020 (context formatter)

## Sub-tasks

- [ ] Implement `query_action(source_id)` factory
- [ ] Implement formatted output
- [ ] Implement `--raw` JSON output
- [ ] Implement `--top-k` flag
- [ ] Add error handling for missing index
- [ ] Add integration test

## Labels

`cli`, `search`

## Estimate

2-3 hours
