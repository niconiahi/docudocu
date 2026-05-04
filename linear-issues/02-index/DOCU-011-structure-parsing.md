# [DOCU-011] Indexer: Structure Parsing

## Summary

Parse normalized llms.txt into a structured representation of headings, paragraphs, and code blocks.

## Context

The llms.txt format uses standard markdown. We need to extract the structure to enable heading-aware chunking.

## Acceptance Criteria

- [ ] Identify headings (H1-H6) with level and text
- [ ] Identify fenced code blocks with language tag
- [ ] Identify paragraphs (text between structural elements)
- [ ] Preserve heading hierarchy (breadcrumb path)
- [ ] Extract anchor IDs from headings (if present) or generate from text
- [ ] Handle edge cases: empty headings, code in headings, nested fences

## Technical Notes

### Data Structures

```go
type Block interface {
    block_type() BlockType
}

type BlockType int

const (
    BlockHeading BlockType = iota
    BlockParagraph
    BlockCode
    BlockList
)

type HeadingBlock struct {
    Level  int      // 1-6
    Text   string
    Anchor string   // "deep-state" or generated
    Path   []string // ["$state", "Deep state"]
}

type CodeBlock struct {
    Language string
    Content  string
}

type ParagraphBlock struct {
    Content string
}

type Document struct {
    Blocks []Block
}

func parse(content string) (*Document, error)
```

### Anchor Generation

```go
// "What is $state?" -> "what-is-state"
// "$effect.pre" -> "effect-pre"
// "API Reference" -> "api-reference"

func generate_anchor(text string) string
```

### Parsing Approach

Line-by-line state machine:
1. Detect heading lines (`^#{1,6} `)
2. Detect code fence start/end (`` ^```(\w*)$ ``)
3. Track current section context
4. Build tree structure

## Sub-tasks

- [ ] Implement heading detection and parsing
- [ ] Implement code block detection and extraction
- [ ] Implement anchor generation with deduplication
- [ ] Implement section tree builder
- [ ] Add unit tests for various doc structures
- [ ] Test with actual Svelte llms.txt content

## Labels

`indexer`, `parsing`

## Estimate

3-4 hours
