# [DOCU-007] HTTP Fetcher

## Summary

Implement HTTP client to fetch llms.txt feeds from svelte.dev.

## Context

The `update` command needs to download the latest documentation from the official feeds. This is the only component that makes network calls.

## Acceptance Criteria

- [ ] Fetch URL with appropriate timeout (30s)
- [ ] Set User-Agent header: `docudocu/1.0`
- [ ] Handle HTTP errors (4xx, 5xx)
- [ ] Handle network errors (timeout, DNS, connection refused)
- [ ] Return content as bytes + content_hash (SHA256)
- [ ] Show download progress for large files

## Technical Notes

```go
type FetchResult struct {
    Content      []byte
    ContentHash  string    // SHA256 hex
    FetchedAt    time.Time
    URL          string
    Size         int64
}

func fetch(url string) (*FetchResult, error)
```

## Error Handling

- Network timeout: "Connection timed out. Check your internet connection."
- 404: "Documentation not found at URL. The feed may have moved."
- 5xx: "Server error. Try again later."

## Dependencies

- None

## Labels

`core`, `network`

## Estimate

2 hours
