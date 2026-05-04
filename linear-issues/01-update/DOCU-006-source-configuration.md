# [DOCU-006] Source Configuration

## Summary

Define the source registry for Svelte and SvelteKit documentation feeds.

## Context

Each source has a known feed URL. This should be centralized and easily extensible for future sources.

## Acceptance Criteria

- [ ] Define `Source` struct with id, name, feed_url
- [ ] Hardcode Svelte and SvelteKit sources
- [ ] Function to get source by ID
- [ ] Function to list all sources
- [ ] Validate source ID in commands

## Technical Notes

```go
type Source struct {
    ID      string // "svelte" or "svelte-kit"
    Name    string // "Svelte" or "SvelteKit"
    FeedURL string // https://svelte.dev/docs/svelte/llms.txt
}

var sources = map[string]Source{
    "svelte": {
        ID:       "svelte",
        Name:     "Svelte",
        FeedURL:  "https://svelte.dev/docs/svelte/llms.txt",
    },
    "svelte-kit": {
        ID:       "svelte-kit",
        Name:     "SvelteKit",
        FeedURL:  "https://svelte.dev/docs/kit/llms.txt",
    },
}

func get_source(id string) (Source, error)
func list_sources() []Source
```

## Dependencies

- None

## Labels

`core`, `config`

## Estimate

1 hour
