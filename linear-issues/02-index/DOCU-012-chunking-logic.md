# [DOCU-012] Indexer: Chunking Logic

## Summary

Implement structure-aware chunking that splits parsed documents into retrieval-optimized units.

## Context

Chunking is the core quality lever for RAG. Our strategy:
- Chunk on heading boundaries (H2/H3)
- Never split code blocks
- Enforce max size, splitting on paragraphs if needed
- Generate stable chunk IDs for incremental updates

## Acceptance Criteria

- [ ] Primary split on H2 headings
- [ ] Secondary split on H3 headings within large H2 sections
- [ ] Tertiary split on paragraph boundaries if still too large
- [ ] **Never** splits inside fenced code blocks
- [ ] Max chunk size: ~400 tokens (~1600 chars)
- [ ] Min chunk size: ~50 tokens (~200 chars) — merge tiny chunks up
- [ ] Each chunk includes:
  - Content text
  - Heading path (breadcrumb)
  - Anchor ID
  - has_code flag
  - token_count estimate
  - Stable chunk_id
- [ ] chunk_id is hash-based for stability:
  ```
  chunk_id = hash(snapshot_id, source_id, heading_path, chunk_index)
  ```
- [ ] content_hash for embedding reuse:
  ```
  content_hash = hash(normalized_chunk_content)
  ```

## Technical Notes

### Data Structures

```go
type Chunk struct {
    ID           string   // Stable ID for this chunk
    SourceID     string   // "svelte" or "svelte-kit"
    SnapshotID   string
    HeadingPath  []string // ["Reactivity", "$state"]
    Anchor       string   // "#state"
    Content      string   // Chunk text content
    ContentHash  string   // For embedding reuse
    HasCode      bool
    TokenCount   int      // Approximate
}
```

### Chunking Algorithm

```
For each H2 section:
  If section size <= max_size:
    Emit as single chunk
  Else:
    For each H3 subsection:
      If subsection size <= max_size:
        Emit as single chunk
      Else:
        Split on paragraph boundaries
        Emit multiple chunks with same heading_path + index

Special handling:
  - Code blocks are atomic (never split)
  - If single code block > max_size: emit as-is (exception)
  - Tiny trailing content: merge with previous chunk
```

### Token Estimation

Simple approximation:
```go
func estimate_tokens(text string) int {
    // ~4 chars per token for English prose
    // ~3 chars per token for code
    return len(text) / 4
}
```

### Chunk ID Generation

```go
func generate_chunk_id(snapshot_id, source_id string, heading_path []string, index int) string {
    input := fmt.Sprintf("%s:%s:%s:%d", snapshot_id, source_id, strings.Join(heading_path, "/"), index)
    hash := sha256.Sum256([]byte(input))
    return hex.EncodeToString(hash[:8]) // 16-char hex
}
```

## Sub-tasks

- [ ] Implement main chunking function
- [ ] Implement heading-boundary detection
- [ ] Implement paragraph-boundary splitting
- [ ] Implement code block protection
- [ ] Implement chunk merging for tiny chunks
- [ ] Implement token estimation
- [ ] Implement chunk_id and content_hash generation
- [ ] Add unit tests
- [ ] Test with actual Svelte docs, verify code blocks intact

## Labels

`indexer`, `chunking`, `core`

## Estimate

4-5 hours
