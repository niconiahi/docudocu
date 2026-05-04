# [DOCU-010] Indexer: Text Normalization

## Summary

Implement text normalization to ensure consistent, stable content hashes across platforms and fetches.

## Context

Before parsing and chunking, raw llms.txt content needs normalization. This ensures:
- Stable hashes (for incremental indexing)
- Consistent parsing behavior
- No platform-specific line ending issues

## Acceptance Criteria

- [ ] Converts CRLF (`\r\n`) to LF (`\n`)
- [ ] Removes trailing whitespace from lines
- [ ] Normalizes multiple blank lines (max 2 consecutive)
- [ ] Trims leading/trailing whitespace from document
- [ ] Preserves code block content exactly (whitespace-sensitive)
- [ ] Returns normalized content + hash
- [ ] Deterministic: same input always produces same output

## Technical Notes

### Function Signature

```go
type NormalizedContent struct {
    Content      string
    ContentHash  string // SHA256 of normalized content
}

func normalize(raw []byte) NormalizedContent
```

### Code Block Preservation

Code blocks (``` fenced) must preserve internal whitespace:

```
Input:
  ```js
    const x = 1;    
  ```

Output (trailing space removed from non-code, but code preserved):
  ```js
    const x = 1;
  ```
```

### Blank Line Normalization

```
Input:
  Some text



  More text

Output:
  Some text

  More text
```

## Sub-tasks

- [ ] Create `internal/indexer/` package
- [ ] Implement line ending normalization
- [ ] Implement trailing whitespace removal
- [ ] Implement blank line collapsing
- [ ] Implement code block detection and preservation
- [ ] Add content hashing
- [ ] Add unit tests with edge cases

## Labels

`indexer`, `parsing`

## Estimate

1-2 hours
