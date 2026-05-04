# docudocu — Architecture Description

> A hybrid search engine for developer documentation, designed with domain-driven principles.

---

## Table of Contents

1. [Fundamentals](#fundamentals)
2. [The Shared Kernel: Chunk](#the-shared-kernel-chunk)
3. [Bounded Contexts](#bounded-contexts)
   - [Acquisition Context](#1-acquisition-context)
   - [Indexing Context](#2-indexing-context)
   - [Search Context](#3-search-context)
   - [Persistence Context](#4-persistence-context)
   - [Presentation Context](#5-presentation-context)
   - [Infrastructure Context](#6-infrastructure-context)
4. [Component Interaction](#component-interaction)
5. [Usage Frequency](#usage-frequency)
6. [Design Decisions](#design-decisions)

---

## Fundamentals

docudocu solves a specific problem: **searching developer documentation effectively**.

Generic search engines fail on developer docs because they don't understand:
- Syntax tokens like `$state`, `on:click`, `+page.svelte`
- Code block semantics vs prose
- Hierarchical documentation structure (sections, subsections)
- The difference between "exact syntax lookup" and "conceptual understanding"

The solution is a **hybrid search engine** that combines:
- **BM25** (lexical search) — finds exact term matches
- **Vector search** (semantic) — finds conceptually similar content

This architecture enables both "what is `$state`" (exact) and "how do I manage reactive data" (conceptual) to return relevant results.

---

## The Shared Kernel: Chunk

At the center of docudocu is a single, shared abstraction: **Chunk**.

```
┌─────────────────────────────────────────────────────────────────┐
│                            Chunk                                │
│                      (Shared Kernel)                            │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│   ID            — unique identifier                             │
│   TargetID      — which documentation source                    │
│   Version       — documentation version                         │
│   FilePath      — original file location                        │
│   HeadingPath   — breadcrumb (["Runes", "$state", "Advanced"])  │
│   Anchor        — URL anchor for deep linking                   │
│   Content       — the actual text                               │
│   ContentHash   — SHA256 for incremental indexing               │
│   HasCode       — contains code blocks?                         │
│   TokenCount    — for relevance scoring                         │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### Why Chunk is Shared

Every bounded context in docudocu operates on Chunks:

| Context | Relationship to Chunk |
|---------|----------------------|
| Acquisition | Determines **what** to fetch (by target/version) |
| Indexing | **Creates** Chunks from raw documentation |
| Search | **Queries** and **ranks** Chunks |
| Persistence | **Stores** and **retrieves** Chunks |
| Presentation | **Formats** Chunks for output |

Chunk is the **lingua franca** — the common language all contexts speak.

### Aggregate Root

In DDD terms, Chunk is the **Aggregate Root** — the primary entity around which consistency is maintained. All operations ultimately create, find, or return Chunks.

---

## Bounded Contexts

docudocu is organized into six bounded contexts, each with its own:
- **Language** — the terminology used within the context
- **Components** — the types and structures that exist
- **Responsibility** — what the context does and doesn't do
- **Packages** — the Go packages that implement it

---

### 1. Acquisition Context

**Question it answers:** *"How do we get documentation from external sources?"*

**Packages:** `internal/source`, `internal/version`, `internal/storage`, `internal/targets`, `internal/lockfile`

#### Language

| Term | Meaning |
|------|---------|
| Target | A documentation source (svelte, svelte-kit, etc.) |
| Version | A specific release of documentation |
| Fetch | Download a tarball from GitHub releases |
| Extract | Unpack documentation files from tarball |
| Sync | Auto-detect targets from package.json |

#### Components

```
Target (internal/targets)
├── ID: string              — "svelte"
├── Name: string            — "Svelte"
├── PackageName: string     — "svelte"
├── GitHubOwner: string     — "sveltejs"
├── GitHubRepo: string      — "svelte"
├── DocsPath: string        — "documentation/docs"
└── TagPrefix: string       — "svelte@"

GitHubSource (internal/source)
├── Fetch(target, version) → downloads tarball
├── Extract(tarball, dest) → unpacks docs
└── GetLatestVersion(target) → finds newest release

VersionManager (internal/version)
├── Save(target, version, metadata)
├── GetCurrent(target) → current version
├── SetCurrent(target, version) → updates symlink
└── List(target) → all versions

PathManager (internal/storage)
├── DataDir() → ~/.docudocu/
├── TargetDir(target) → ~/.docudocu/targets/svelte/
├── VersionDir(target, version) → .../versions/5.48.5/
├── IndexDir(target) → ~/.docudocu/indexes/svelte/
└── DBPath() → ~/.docudocu/db/docudocu.sqlite

LockfileParser (internal/lockfile)
├── ParsePackageJSON(path) → dependencies map
└── ParsePNPMLock(path) → resolved versions
```

#### Responsibility

**Does:**
- Know about GitHub releases and tarballs
- Manage target registry (which docs are supported)
- Track version metadata (fetched_at, content_hash)
- Manage directory structure and symlinks
- Parse package.json for auto-sync

**Does NOT:**
- Parse or understand documentation content
- Know about search or indexing
- Handle user authentication

---

### 2. Indexing Context

**Question it answers:** *"How do we transform raw documentation into searchable units?"*

**Packages:** `internal/indexer`

#### Language

| Term | Meaning |
|------|---------|
| Normalize | Convert raw bytes to clean, consistent text (CRLF → LF, UTF-8) |
| Parse | Extract structure from markdown (headings, code blocks, paragraphs) |
| Block | A structural unit: HeadingBlock, CodeBlock, ParagraphBlock |
| Document | A parsed file containing ordered Blocks |
| Content Hash | SHA256 of normalized content, enables incremental indexing |

#### Components

```
NormalizedContent
├── Content: string      — cleaned text
└── ContentHash: string  — SHA256 hash

Document
├── FilePath: string     — source file
└── Blocks: []Block      — ordered structural units

Block (interface)
├── HeadingBlock   — level, text, anchor, path
├── CodeBlock      — language, content
└── ParagraphBlock — content
```

#### Responsibility

**Does:**
- Read raw markdown files
- Normalize encoding and line endings
- Parse markdown into structural blocks
- Split documents into appropriately-sized Chunks
- Calculate content hashes for change detection

**Does NOT:**
- Know how to fetch documentation
- Know how search works
- Know how data is persisted

#### Transformation Pipeline

```
Raw Bytes
    │
    ▼
┌─────────────────┐
│   Normalize()   │  → NormalizedContent (clean text + hash)
└─────────────────┘
    │
    ▼
┌─────────────────┐
│    Parse()      │  → Document (file + blocks)
└─────────────────┘
    │
    ▼
┌─────────────────┐
│    Chunk()      │  → []Chunk (searchable units)
└─────────────────┘
```

---

### 3. Search Context

**Question it answers:** *"How do we find the most relevant content for a query?"*

**Packages:** `internal/search`, `internal/embedding`, `internal/hunspell`

#### Language

| Term | Meaning |
|------|---------|
| Query | User's search input |
| Preprocess | Clean and correct query (typo fixing, expansion) |
| Embed | Convert text to dense vector (via Ollama) |
| BM25 | Best Match 25, a lexical ranking algorithm |
| Vector Search | Semantic search using cosine similarity |
| Hybrid | Combining BM25 and vector scores |
| Alpha | Weight parameter: 0.0 = pure BM25, 1.0 = pure vector |
| Top-K | Number of results to return |
| Score | Relevance ranking (higher = more relevant) |
| Fuzzy | Approximate matching (Levenshtein distance) |
| Word Forms | Linguistic variations (run → running, ran) |

#### Components

```
QueryPreprocessor (internal/search/preprocess.go)
├── Preprocess(query) → corrected query
├── CorrectTypos(query) → fixed spelling
└── ExpandTerms(query) → add word forms

Hunspell (internal/hunspell)
├── Check(word) → is word spelled correctly?
├── Suggest(word) → spelling suggestions
└── (CGO bindings to libhunspell)

WordFormExpander (internal/search/wordforms)
├── Expand(word) → linguistic variations
└── (stemming, conjugation)

BM25Index (internal/search/bm25.go)
├── doc_freq: map[string]int
├── term_freq: map[string]map[string]int
├── doc_lengths: map[string]int
├── avg_doc_length: float64
├── doc_count: int
│
├── Add(chunk_id, content)
├── Search(query, top_k) → []BM25Result
├── SearchWithFuzzy(query, top_k) → []BM25Result
├── CheckTerms(terms) → map[string]bool
├── Save(path) / Load(path)

VectorIndex (internal/search/vector.go)
├── vectors: map[string][]float32
│
├── Add(chunk_id, vector)
├── Search(query_vector, top_k) → []VectorResult
├── Save(path) / Load(path)

HybridSearcher (internal/search/hybrid.go)
├── bm25: *BM25Index
├── vector: *VectorIndex
├── database: *Database
├── embedder: Embedder
│
├── Search(query, embedding, top_k, alpha) → []SearchResult
└── SearchQuery(ctx, query, top_k, alpha) → []SearchResult

OllamaClient (internal/embedding/ollama.go)
├── url: string
├── model: string
├── timeout: Duration
│
├── Embed(ctx, text) → ([]float32, error)
├── EmbedBatch(ctx, texts, progress) → ([][]float32, error)
└── Ping(ctx) → error
```

#### Responsibility

**Does:**
- Preprocess queries (typo correction, word expansion)
- Embed queries into vectors
- Search BM25 index for lexical matches
- Search vector index for semantic matches
- Combine and rank results using hybrid scoring
- Return top-k most relevant Chunks

**Does NOT:**
- Know how Chunks were created
- Decide what gets indexed
- Format output for users

#### Search Flow

```
User Query: "how do I use $state"
    │
    ▼
┌─────────────────────────────────────────────────┐
│           QueryPreprocessor                      │
│   (typo correction, word form expansion)         │
└─────────────────────────────────────────────────┘
    │
    ▼
┌─────────────────────────────────────────────────┐
│              HybridSearcher                      │
└─────────────────────────────────────────────────┘
    │
    ├─────────────────────┬─────────────────────┐
    │                     │                     │
    ▼                     ▼                     │
┌──────────┐       ┌─────────────┐              │
│ Embedder │       │ BM25Index   │              │
│ .Embed() │       │ .Search()   │              │
└──────────┘       └─────────────┘              │
    │                     │                     │
    ▼                     │                     │
┌─────────────┐           │                     │
│ VectorIndex │           │                     │
│ .Search()   │           │                     │
└─────────────┘           │                     │
    │                     │                     │
    └──────────┬──────────┘                     │
               │                                │
               ▼                                │
       ┌───────────────┐                        │
       │ Merge/Rerank  │  ← alpha weighting     │
       └───────────────┘                        │
               │                                │
               ▼                                │
       ┌───────────────┐                        │
       │   Database    │  ← fetch full content  │
       │  .GetChunk()  │                        │
       └───────────────┘                        │
               │
               ▼
        []SearchResult
```

---

### 4. Persistence Context

**Question it answers:** *"How do we durably store and efficiently retrieve data?"*

**Packages:** `internal/db`

#### Language

| Term | Meaning |
|------|---------|
| Store | Write data to SQLite |
| Get | Retrieve data by ID |
| Save | Persist index state to disk (.gob files) |
| Load | Restore index state from disk |
| Content Hash | Used for deduplication and incremental updates |
| Index State | Metadata about indexing progress |

#### Components

```
Database (internal/db/db.go)
├── conn: *sql.DB
│
├── SaveChunks(chunks) → error
├── GetChunk(id) → (*StoredChunk, error)
├── GetChunkByContentHash(hash) → (*StoredChunk, error)
├── MarkChunkEmbedded(id) → error
└── SaveIndexState(state) → error

StoredChunk
├── ID: string
├── TargetID: string
├── Version: string
├── FilePath: string
├── HeadingPath: []string
├── Content: string
├── ContentHash: string
└── EmbeddedAt: *time.Time
```

#### Responsibility

**Does:**
- Store Chunks in SQLite
- Retrieve Chunks by ID or content hash
- Track embedding status (for incremental indexing)
- Persist index state

**Does NOT:**
- Know what a Chunk means
- Understand search relevance
- Make decisions about what to index

#### Storage Layout

```
~/.docudocu/
├── targets/
│   └── svelte/
│       ├── current -> versions/5.48.5/
│       └── versions/
│           └── 5.48.5/
│               ├── meta.json
│               └── documentation/
├── indexes/
│   └── svelte/
│       ├── bm25.gob       — Serialized BM25 index
│       └── vectors.gob    — Serialized vector index
└── db/
    └── docudocu.sqlite    — Chunks, targets, state
```

---

### 5. Presentation Context

**Question it answers:** *"How do we format and deliver results to users?"*

**Packages:** `internal/search` (formatter), `internal/mcp`

#### Language

| Term | Meaning |
|------|---------|
| Format | Convert SearchResults to output |
| Context | LLM-ready markdown with citations |
| MCP | Model Context Protocol (Claude Code integration) |
| JSON-RPC | Protocol for MCP communication |
| Tool | MCP operation (search, status, etc.) |

#### Components

```
Formatter (internal/search/formatter.go)
├── FormatContext(results, query, config) → LLM markdown
├── FormatForCLI(results) → human-readable output
├── FormatAsJSON(results) → machine-readable JSON
└── truncate_content_safely() → respects code fences

MCPServer (internal/mcp/server.go)
├── Run(ctx) → starts JSON-RPC server on stdio
├── handle_initialize() → server capabilities
├── handle_tools_list() → available tools
└── handle_tools_call() → execute tool

MCPTools (internal/mcp/tools.go)
├── docudocu_search → search documentation
├── docudocu_get_context → LLM-ready results
├── docudocu_list_sources → available targets
└── docudocu_status → index health
```

#### Responsibility

**Does:**
- Format search results for different consumers (CLI, LLM, JSON)
- Implement MCP protocol for Claude Code integration
- Handle JSON-RPC communication
- Respect token limits and code fence integrity

**Does NOT:**
- Perform search operations (delegates to Search context)
- Know about storage internals
- Handle authentication

---

### 6. Infrastructure Context

**Question it answers:** *"How do we handle cross-cutting concerns?"*

**Packages:** `internal/license`, `internal/commands`

#### Language

| Term | Meaning |
|------|---------|
| License | Ed25519-signed authorization key |
| Activate | Store and validate a license key |
| Guard | Check license before protected operations |
| Command | CLI operation (update, index, query, etc.) |

#### Components

```
License (internal/license)
├── Parse(key) → License struct
├── Verify(payload, signature) → bool
├── Save(key) → store to disk
├── Load() → retrieve from disk
├── GetActiveLicense() → current license
└── RequireLicense() → guard function

Commands (internal/commands)
├── Activate(args) → license activation
├── License() → show license status
├── Update(args) → fetch documentation
├── Index(args) → build indexes
├── Query(args) → search documentation
├── Status(args) → show status
├── Serve(args) → start MCP server
├── Sync(args) → auto-index from package.json
└── Help() → show help text
```

#### Responsibility

**Does:**
- Validate Ed25519 license signatures
- Gate access to protected commands
- Route CLI commands to appropriate handlers
- Orchestrate operations across contexts

**Does NOT:**
- Implement business logic (delegates to other contexts)
- Know about search algorithms
- Handle data persistence directly

---

## Component Interaction

### How Contexts Communicate

```
┌─────────────────────────────────────────────────────────────────────┐
│                                                                     │
│   INFRASTRUCTURE CONTEXT (Commands, License)                        │
│   Orchestrates all operations, validates license                    │
│                                                                     │
└────────────────────────────────┬────────────────────────────────────┘
                                 │
         ┌───────────────────────┼───────────────────────┐
         │                       │                       │
         ▼                       ▼                       ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│  ACQUISITION    │    │    INDEXING     │    │     SEARCH      │
│                 │    │                 │    │                 │
│  Target         │───▶│  Normalize      │    │  Preprocess     │
│  Source         │    │  Parse          │───▶│  BM25Index      │
│  Version        │    │  Chunk          │    │  VectorIndex    │
│  Lockfile       │    │                 │    │  HybridSearcher │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         │                       │                       │
         └───────────────────────┼───────────────────────┘
                                 │
                                 ▼
              ┌─────────────────────────────────────────┐
              │         PERSISTENCE CONTEXT             │
              │                                         │
              │   Database, StoredChunk, .gob files     │
              └─────────────────────────────────────────┘
                                 │
                                 ▼
              ┌─────────────────────────────────────────┐
              │        PRESENTATION CONTEXT             │
              │                                         │
              │   Formatter, MCP Server                 │
              └─────────────────────────────────────────┘
                                 │
                                 ▼
                           User / Claude
```

### Contract Types

These types cross context boundaries:

| Type | From | To | Purpose |
|------|------|-----|---------|
| `Target` | Acquisition | Indexing, Persistence | What to fetch/index |
| `Chunk` | Indexing | Persistence, Search | The shared kernel |
| `StoredChunk` | Persistence | Search | Database representation |
| `SearchResult` | Search | Presentation | Query response |
| `FormattedContext` | Presentation | User/Claude | Final output |

---

## Usage Frequency

### Usage Pyramid

```
                        ▲
                       /│\
                      / │ \        Chunk
                     /  │  \       (touched by EVERYTHING)
                    /   │   \
                   /    │    \
                  /     │     \    Database
                 /      │      \   (every read/write)
                /       │       \
               /        │        \
              /         │         \  BM25Index, VectorIndex
             /          │          \ HybridSearcher
            /           │           \ (every search)
           /            │            \
          /             │             \ OllamaClient, SearchResult
         /              │              \ Formatter, Preprocessor
        /               │               \ (per query/index)
       /                │                \
      /                 │                 \ Document, Blocks, Source
     /                  │                  \ Version, Lockfile
    /                   │                   \ (acquisition/indexing)
   /                    │                    \
  /─────────────────────│─────────────────────\ Target, License
                                               (configuration, rare)
```

### By Phase

**Acquisition Phase** (on-demand):

| Component | Operations | Notes |
|-----------|------------|-------|
| Target | 1 lookup | Configuration |
| GitHubSource | 1 fetch | Downloads tarball |
| VersionManager | 1 save | Records metadata |
| PathManager | ~5 calls | Directory management |

**Indexing Phase** (batch, infrequent):

| Component | Operations | Notes |
|-----------|------------|-------|
| NormalizedContent | ~N files | Created then discarded |
| Document/Blocks | ~N parses | Intermediate, discarded |
| Chunk | ~5-20N created | Main output |
| OllamaClient | ~5-20N embeddings | **Slowest operation** |
| Database | ~5-20N inserts | Batch write |
| BM25Index | 1 build, 1 save | Fast |
| VectorIndex | 1 build, 1 save | Fast |

**Search Phase** (per query, frequent):

| Component | Operations | Notes |
|-----------|------------|-------|
| Preprocessor | 1 per query | Typo correction |
| HybridSearcher | 1 per query | Orchestrator |
| OllamaClient | 1 embed | Single query embedding |
| BM25Index | 1 search | In-memory, fast |
| VectorIndex | 1 search | In-memory, fast |
| Database | ~10-20 fetches | Top-k chunk retrieval |
| Formatter | 1 format | Output generation |

---

## Design Decisions

### Why Hybrid Search?

Pure lexical search (BM25) misses:
- Synonyms ("reactive state" vs "$state")
- Conceptual similarity ("manage data" vs "state management")

Pure vector search misses:
- Exact syntax ("$state" must match "$state")
- Precise token matching ("+page.svelte")

Hybrid combines both, using `alpha` to weight:
- `alpha = 0.0` → pure BM25 (exact match priority)
- `alpha = 1.0` → pure vector (semantic priority)
- `alpha = 0.3` → typical (slight BM25 bias for developer docs)

### Why Query Preprocessing?

Developer queries often contain:
- **Typos** — "rective" instead of "reactive"
- **Partial terms** — "preload" when docs say "preloading"

Hunspell + word form expansion catches these before search.

### Why Content Hash?

Embedding is expensive (~100ms per chunk via Ollama). Content hash enables:
- **Skip unchanged content** — if hash matches, skip re-embedding
- **Detect changes** — if hash differs, re-embed
- **Incremental indexing** — only process what changed

### Why Separate Indexes?

BM25 and vector indexes are stored separately (`.gob` files) because:
- **Load once, search many** — indexes load at startup, live in memory
- **Different update patterns** — BM25 can update incrementally, vectors require re-embedding
- **Isolation** — can rebuild one without affecting the other

### Why SQLite + .gob?

- **SQLite** for structured data (chunks, targets, state) — queryable, ACID
- **.gob files** for indexes — fast serialization, memory-mapped at runtime

### Why Six Contexts?

| Context | Responsibility | Can Test Without |
|---------|---------------|------------------|
| Acquisition | Get documentation | Everything else |
| Indexing | Transform to chunks | Acquisition, Search, Presentation |
| Search | Find relevant content | Acquisition, Indexing |
| Persistence | Store/retrieve data | Business logic |
| Presentation | Format output | Search internals |
| Infrastructure | Orchestrate & guard | All contexts |

This isolation enables focused unit tests and clear boundaries.

---

## Summary

docudocu is a **domain-driven hybrid search engine** with:

- **One Shared Kernel**: Chunk (the universal currency)
- **Six Bounded Contexts**: Acquisition, Indexing, Search, Persistence, Presentation, Infrastructure
- **Clear Contracts**: Types that cross boundaries are explicit
- **Isolation**: Each context has focused responsibility

The architecture prioritizes:
1. **Clarity** — read the diagram, understand the system
2. **Testability** — each component works in isolation
3. **Performance** — expensive operations (embedding) are minimized via caching
4. **Flexibility** — hybrid search adapts to different query types

---

*Architecture diagram: `docs/docudocu-class-diagram.png`*
