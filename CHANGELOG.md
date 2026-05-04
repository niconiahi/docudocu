# Changelog

## Step 0: Licensing System

Ed25519 offline license verification for CLI monetization.

### New Commands

```bash
docudocu activate <key>   # Activate a license
docudocu license          # Show license status
docudocu help             # Show help
```

### New Packages

**`internal/license`** - License verification
- `License` struct with `Email`, `CreatedAt`
- `Parse(key)` - Decode and verify license key signature
- `Verify(payload, signature)` - Ed25519 signature verification
- `PublicKey` - Embedded Ed25519 public key
- `Save(key)` - Store license to `~/.docudocu/license.key`
- `Load()` - Read license from storage
- `GetActiveLicense()` - Load and parse current license
- `RequireLicense()` - Guard function for protected commands

**`internal/commands`**
- `Activate(args)` - Validate and store license
- `License()` - Display license status
- `Help()` - Show CLI help

### License Format

```
base64(payload).base64(signature)
```

**Payload:**
```json
{
  "email": "user@example.com",
  "created_at": "2026-01-27T00:00:00Z"
}
```

### Dev License Key

```
eyJjcmVhdGVkX2F0IjoiMjAyNi0wMS0yOFQwMDowOToyOFoiLCJlbWFpbCI6InRlc3RAZXhhbXBsZS5jb20ifQ==.lGcQzLOqzDCr3DNvBRxp3T18hyotGsVWYjnkPGULnL5dwHl9BOJDrxCzAQ9QeJkmBaI9at3956CXcWOt/xo1Cg==
```

### Files

- `dev_private_key.txt` - Ed25519 private key for generating test licenses

---

## Step 1: Update Command

Fetch and store documentation snapshots from Svelte and SvelteKit official feeds.

### New Commands

```bash
docudocu svelte update       # Fetch latest Svelte docs
docudocu svelte-kit update   # Fetch latest SvelteKit docs
```

### New Packages

**`internal/storage`** - Data directory management
- `DataDir()` - Base directory (`~/.docudocu/`), respects `DOCUDOCU_DATA_DIR` env
- `SourceDir(source)` - Source-specific directory
- `SnapshotsDir(source)` - Snapshots directory for a source
- `SnapshotDir(source, id)` - Specific snapshot directory
- `CurrentSnapshotDir(source)` - Symlink to current snapshot
- `IndexDir(source)` - Index directory for a source
- `DBPath()` - SQLite database path
- `EnsureDataDirs(source)` - Create all required directories

**`internal/sources`** - Source registry
- `Source` struct with `ID`, `Name`, `FeedURL`
- `Get(id)` - Get source by ID
- `List()` - List all sources
- `IsValid(id)` - Check if source ID exists

**`internal/fetcher`** - HTTP fetcher
- `Result` struct with `Content`, `ContentHash` (SHA256), `FetchedAt`, `URL`, `Size`
- `Fetch(url)` - Fetch URL with 30s timeout, returns content and hash

**`internal/snapshot`** - Snapshot storage
- `Snapshot` struct with `ID`, `SourceID`, `FetchedAt`, `ContentHash`, `FeedURL`, `SizeBytes`
- `Create(sourceID, result)` - Create new snapshot from fetch result
- `GetCurrent(sourceID)` - Get current snapshot metadata
- `List(sourceID)` - List all snapshots for a source

**`internal/commands`**
- `Update(sourceID)` - Fetch and store docs, skip if unchanged

### Directory Structure

```
~/.docudocu/
├── sources/
│   ├── svelte/
│   │   ├── current -> snapshots/<id>/
│   │   └── snapshots/
│   │       └── snap_YYYYMMDD_HHMMSS/
│   │           ├── raw.txt
│   │           └── meta.json
│   └── svelte-kit/
│       └── ...
├── db/
└── indexes/
```

### Snapshot Format

**meta.json:**
```json
{
  "snapshot_id": "snap_20260128_011148",
  "source_id": "svelte",
  "fetched_at": "2026-01-28T01:11:48Z",
  "content_hash": "cdeb5ed2...",
  "feed_url": "https://svelte.dev/docs/svelte/llms.txt",
  "size_bytes": 470765
}
```

---

## Step 2: Index Command

Full indexing pipeline for GitHub-sourced documentation: normalize → parse → chunk → embed → index.

### New Commands

```bash
docudocu index svelte           # Index current version
docudocu index svelte@5.48.5    # Index specific version
docudocu index svelte --full    # Force full reindex
```

### [DOCU-010] Indexer: Text Normalization

**Package**: `internal/indexer`

**Types**:
- `NormalizedContent` - contains `Content` (string) and `ContentHash` (SHA256)

**Functions**:
- `Normalize(raw []byte) NormalizedContent` - CRLF→LF, trailing whitespace removal, blank line collapse, code block preservation

### [DOCU-011] Indexer: Structure Parsing

**Package**: `internal/indexer`

**Types**:
- `BlockType` - enum: `BLOCK_HEADING`, `BLOCK_PARAGRAPH`, `BLOCK_CODE`
- `Block` - parsed block with `Type`, `Content`, `Level`, `Language`, `Anchor`, `HeadingPath`
- `Document` - contains `FilePath` and `Blocks`

**Functions**:
- `Parse(file_path string, content string) (*Document, error)` - parses markdown into structured blocks
- `GenerateAnchor(text string) string` - generates URL-safe anchors from heading text

### [DOCU-012] Indexer: Chunking Logic

**Package**: `internal/indexer`

**Constants**:
- `MIN_CHUNK_CHARS = 200` - minimum chunk size before merging
- `MAX_CHUNK_CHARS = 4000` - maximum chunk size before splitting

**Types**:
- `Chunk` - retrieval unit with `ID`, `TargetID`, `Version`, `FilePath`, `HeadingPath`, `Anchor`, `Content`, `ContentHash`, `HasCode`, `TokenCount`

**Functions**:
- `GenerateChunks(doc *Document, target_id string, version string) []Chunk` - structure-aware chunking at H2/H3 boundaries
- `EstimateTokens(text string) int` - rough token count estimation

### [DOCU-013] Indexer: SQLite Database

**Package**: `internal/db`

**Types**:
- `Database` - SQLite connection wrapper
- `IndexState` - tracks indexing state per target/version
- `StoredChunk` - chunk with database metadata including `EmbeddedAt`

**Functions**:
- `Open() (*Database, error)` - opens database at `~/.docudocu/db/docudocu.sqlite`
- `OpenMemory() (*Database, error)` - opens in-memory database for testing

**Methods**:
- `(*Database) SaveChunk(chunk)` - upsert single chunk
- `(*Database) SaveChunks(chunks)` - batch upsert with transaction
- `(*Database) GetChunk(id)` - retrieve by ID
- `(*Database) GetChunksByVersion(target_id, version)` - retrieve all chunks for version
- `(*Database) GetChunkByContentHash(hash)` - find chunk by content hash
- `(*Database) GetUnembeddedChunks(target_id, version)` - chunks needing embedding
- `(*Database) MarkChunkEmbedded(id)` - mark chunk as embedded
- `(*Database) DeleteChunksByVersion(target_id, version)` - delete all chunks for version
- `(*Database) CountChunks(target_id, version)` - count chunks
- `(*Database) SaveIndexState(state)` - upsert index state
- `(*Database) GetIndexState(target_id, version)` - retrieve index state

### [DOCU-014] Indexer: Ollama Embedding Client

**Package**: `internal/embedding`

**Constants**:
- `DEFAULT_URL = "http://localhost:11434"` - Ollama server URL
- `DEFAULT_MODEL = "gte-Qwen2-1.5B-instruct"` - embedding model
- `DEFAULT_TIMEOUT = 30 * time.Second` - request timeout

**Types**:
- `OllamaClient` - HTTP client for Ollama API
- `OllamaOption` - functional option for client configuration
- `ProgressFunc` - callback for batch progress `func(current, total int)`

**Errors**:
- `ERROR_OLLAMA_NOT_RUNNING` - Ollama server not responding
- `ERROR_MODEL_NOT_FOUND` - embedding model not pulled
- `ERROR_EMBEDDING_FAILED` - embedding generation failed

**Functions**:
- `NewOllamaClient(options ...OllamaOption) *OllamaClient` - create client with options
- `WithURL(url string) OllamaOption` - set custom URL
- `WithModel(model string) OllamaOption` - set custom model
- `WithTimeout(timeout time.Duration) OllamaOption` - set custom timeout

**Methods**:
- `(*OllamaClient) Embed(ctx, text) ([]float32, error)` - generate single embedding
- `(*OllamaClient) EmbedBatch(ctx, texts, progress) ([][]float32, error)` - generate batch embeddings
- `(*OllamaClient) Ping(ctx) error` - check server availability
- `(*OllamaClient) HasModel(ctx, model) (bool, error)` - check if model is pulled
- `(*OllamaClient) Model() string` - get configured model name
- `(*OllamaClient) URL() string` - get configured URL

### [DOCU-015] Indexer: Vector Index

**Package**: `internal/search`

**Constants**:
- `VECTOR_DIMENSION = 1536` - embedding dimension for gte-Qwen2-1.5B-instruct

**Types**:
- `VectorIndex` - in-memory vector storage with GOB persistence
- `VectorItem` - contains `ChunkID` and `Vector`
- `VectorResult` - contains `ChunkID` and `Score` (0-1, higher is more similar)

**Functions**:
- `NewVectorIndex() *VectorIndex` - create empty index
- `cosine_similarity(a, b []float32) float32` - normalized cosine similarity (0-1)

**Methods**:
- `(*VectorIndex) Add(chunk_id, vector) error` - add/update vector
- `(*VectorIndex) AddBatch(items) error` - batch add vectors
- `(*VectorIndex) Search(query, top_k) []VectorResult` - find top-k similar vectors
- `(*VectorIndex) Delete(chunk_id) error` - remove vector
- `(*VectorIndex) Count() int` - number of vectors
- `(*VectorIndex) Has(chunk_id) bool` - check if vector exists
- `(*VectorIndex) Clear()` - remove all vectors
- `(*VectorIndex) Save(path) error` - persist to GOB file
- `(*VectorIndex) Load(path) error` - load from GOB file

### [DOCU-016] Indexer: BM25 Lexical Index

**Package**: `internal/search`

**Constants**:
- `BM25_K1 = 1.2` - term frequency saturation
- `BM25_B = 0.75` - length normalization

**Types**:
- `BM25Index` - inverted index with BM25 scoring
- `BM25Item` - contains `ChunkID` and `Content`
- `BM25Result` - contains `ChunkID` and `Score`

**Functions**:
- `NewBM25Index() *BM25Index` - create empty index
- `Tokenize(text string) []string` - dev-token-preserving tokenizer

**Methods**:
- `(*BM25Index) Add(chunk_id, content)` - add document
- `(*BM25Index) AddBatch(items)` - batch add documents
- `(*BM25Index) Search(query, top_k) []BM25Result` - BM25 ranked search
- `(*BM25Index) Delete(chunk_id)` - remove document
- `(*BM25Index) Count() int` - number of documents
- `(*BM25Index) Has(chunk_id) bool` - check if document exists
- `(*BM25Index) Clear()` - remove all documents
- `(*BM25Index) Save(path) error` - persist to GOB file
- `(*BM25Index) Load(path) error` - load from GOB file

**Tokenizer preserves**:
- Svelte runes: `$state`, `$derived`, `$effect`
- Svelte files: `+page.svelte`, `+layout.server.ts`
- Package names: `@sveltejs/kit`, `@types/node`
- Directives: `on:click`, `bind:value`, `use:action`
- CSS variables: `--theme-color`
- Snippet syntax: `{#each}`, `{@render}`

### [DOCU-017] CLI: Index Command

**Package**: `internal/commands`

**Functions**:
- `Index(args []string)` - orchestrates full indexing pipeline

**Pipeline**:
1. Verify license
2. Check Ollama availability and model
3. Find markdown files in `~/.docudocu/targets/{target}/versions/{version}/documentation/`
4. For each file: normalize → parse → chunk
5. Store chunks in SQLite
6. Generate embeddings (incremental by content_hash)
7. Build/update vector index
8. Build/update BM25 index
9. Save indexes to disk
10. Record index state

**Flags**:
- `--full` / `-f` - force complete reindex (skip incremental)

### Directory Structure

```
~/.docudocu/
├── targets/
│   └── svelte/
│       ├── current -> versions/5.48.5/
│       └── versions/
│           └── 5.48.5/
│               ├── meta.json
│               └── documentation/
│                   └── *.md
├── indexes/
│   └── svelte/
│       ├── vectors.gob    # Vector index
│       └── bm25.gob       # BM25 index
└── db/
    └── docudocu.sqlite    # Chunks and index state
```

---

## Step 3: Query Command

Hybrid search combining BM25 lexical and vector semantic search for documentation retrieval.

### New Commands

```bash
docudocu query svelte "how to use $state"     # Search documentation
docudocu query svelte@5.16.0 "reactive state" # Search specific version
docudocu query svelte "hooks" --top-k 10      # Return more results
docudocu query svelte "events" --raw          # JSON output
```

### [DOCU-018] Search: Hybrid Retrieval Engine

**Package**: `internal/search`

**Types**:
- `SearchResult` - unified result with `ChunkID`, `Score`, `FilePath`, `HeadingPath`, `Anchor`, `Content`, `HasCode`, `TokenCount`
- `HybridSearcher` - combines BM25 and vector search

**Functions**:
- `NewHybridSearcher(bm25, vector, database) *HybridSearcher` - create hybrid searcher

**Methods**:
- `(*HybridSearcher) Search(query, embedding, top_k, alpha) ([]SearchResult, error)` - hybrid search
- `(*HybridSearcher) SearchBM25Only(query, top_k) ([]SearchResult, error)` - lexical only
- `(*HybridSearcher) SearchVectorOnly(embedding, top_k) ([]SearchResult, error)` - semantic only

**Score Fusion**:
- BM25 scores normalized to [0,1] using min-max normalization
- Combined score: `(1-alpha) * bm25_score + alpha * vector_score`
- Default alpha: 0.5 (equal weight)

### [DOCU-019] Search: Result Deduplication

**Package**: `internal/search`

Built into `HybridSearcher`:
- Deduplicates by chunk ID when same chunk appears in both BM25 and vector results
- Combines scores for chunks appearing in both result sets
- Results sorted by combined score descending

### [DOCU-020] Search: Context Formatter

**Package**: `internal/search`

**Constants**:
- `DEFAULT_MAX_TOKENS = 2000` - max tokens in formatted output
- `CHARS_PER_TOKEN = 4` - rough character to token ratio

**Types**:
- `FormatConfig` - configuration with `MaxTokens`, `IncludeCitation`, `IncludeScores`
- `FormattedContext` - formatted result with `Context`, `Query`, `Source`, `ResultCount`, `Truncated`

**Functions**:
- `DefaultFormatConfig() FormatConfig` - sensible defaults
- `FormatContext(results, query, source, config) FormattedContext` - LLM-ready markdown
- `FormatForCLI(results, show_content) string` - human-readable CLI output
- `FormatAsJSON(results, query, source) (string, error)` - machine-readable JSON
- `truncate_content_safely(content, max_chars) string` - truncates without breaking code fences

**CLI Output Format**:
```
[1] Svelte > Runes > $state
    File: 02-runes/01-state.md
    Score: 0.850
    The $state rune creates reactive state...
```

**LLM Context Format**:
```markdown
## [1] Svelte > Runes > $state
Source: 02-runes/01-state.md#state

The $state rune creates reactive state...

---
```

**Code Fence Safety**: `truncate_content_safely` ensures truncation doesn't leave unclosed code fences:
- Detects content starting with ` ``` ` and handles specially
- Shows first 5 lines + `...` + closing fence for long code blocks
- Counts open fences and truncates before last fence if would leave unclosed

### [DOCU-021] CLI: Query Command

**Package**: `internal/commands`

**Constants**:
- `DEFAULT_TOP_K = 5` - default number of results
- `DEFAULT_ALPHA = 0.5` - default BM25/vector weighting

**Functions**:
- `Query(args []string)` - orchestrates search pipeline

**Pipeline**:
1. Verify license
2. Parse target and query from args
3. Check index exists
4. Check Ollama availability
5. Load indexes from disk
6. Embed query
7. Run hybrid search
8. Format and display results

**Flags**:
- `--top-k N` / `-k N` - number of results (default: 5)
- `--raw` / `-r` - output as JSON

### Integration Tests

**File**: `integration/search_documentation_test.go`

Tests:
- `TestSearchDocumentation_FullPipeline` - end-to-end search
- `TestSearchDocumentation_HybridCombinesResults` - BM25 + vector fusion
- `TestSearchDocumentation_Deduplication` - no duplicate results
- `TestSearchDocumentation_DevTokensFound` - $state, on:click, etc. searchable
- `TestSearchDocumentation_FormatterOutput` - CLI, JSON, LLM formats
- `TestSearchDocumentation_EmptyResults` - graceful empty handling
- `TestSearchDocumentation_TopKRespected` - limit enforced

---

## Step 4: Status Command

Diagnostics command for checking documentation health, index status, and Ollama availability.

### New Commands

```bash
docudocu status svelte       # Show Svelte documentation status
docudocu status svelte-kit   # Show SvelteKit documentation status
```

### [DOCU-022] CLI: Status Command

**Package**: `internal/commands`

**Functions**:
- `Status(args []string)` - main status command handler
- `print_status(target)` - orchestrates status output
- `print_version_status(target_id)` - shows version/download info
- `print_index_status(target_id)` - shows index health and file sizes
- `print_ollama_status()` - shows Ollama server and model status
- `format_bytes(bytes) string` - human-readable byte formatting
- `truncate_hash(hash) string` - truncates hash for display
- `shorten_path(path) string` - replaces home dir with ~

**Output Sections**:

1. **Version** - Current version, fetch date, size, content hash
2. **Index** - Status (Ready/Not indexed), chunk count, indexed date, file sizes
3. **Ollama** - Server status, URL, model availability

**Features**:
- Detects stale index (content hash mismatch between version and index)
- Shows actionable hints when components are missing
- Protected by license gate
- Handles all edge cases gracefully (no version, no index, Ollama down)

**CLI Output Format**:
```
Svelte Documentation Status
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

Version
  Current:    5.16.0
  Fetched:    2026-01-28 18:47:16
  Size:       1.3 MB
  Hash:       5079db5d...

Index
  Status:     Ready ✓
  Chunks:     491
  Indexed:    2026-01-28 15:51:55
  Vectors:    ~/.docudocu/indexes/svelte/vectors.gob (4.2 MB)
  BM25:       ~/.docudocu/indexes/svelte/bm25.gob (258.5 KB)

Ollama
  Status:     Running ✓
  URL:        http://localhost:11434
  Model:      rjmalagon/gte-qwen2-1.5b-instruct-embed-f16 ✓
```

---

## Step 5: MCP Server

Model Context Protocol (MCP) server for Claude Code integration. Enables Claude to search local documentation.

### New Commands

```bash
docudocu serve              # Start MCP server (default: svelte)
docudocu serve svelte-kit   # Start MCP server for SvelteKit
```

### Claude Code Configuration

Add to `~/.claude/settings.json`:

```json
{
  "mcpServers": {
    "docudocu": {
      "command": "/path/to/docudocu",
      "args": ["serve"]
    }
  }
}
```

### [DOCU-023] MCP: Protocol Handler

**Package**: `internal/mcp`

**Constants**:
- `PROTOCOL_VERSION = "2024-11-05"` - MCP protocol version
- `SERVER_NAME = "docudocu"` - Server name
- `SERVER_VERSION = "1.0.0"` - Server version

**Types**:
- `Server` - MCP server with JSON-RPC handling
- `Request` - JSON-RPC request
- `Response` - JSON-RPC response
- `Error` - JSON-RPC error
- `ToolProvider` - Interface for tool operations

**Functions**:
- `NewServer(tools ToolProvider) *Server` - creates MCP server

**Methods**:
- `(*Server) Run(ctx) error` - runs server, reads stdin, writes stdout
- `(*Server) handle_message(data)` - routes JSON-RPC messages
- `(*Server) handle_initialize(params)` - handles initialize method
- `(*Server) handle_tools_list(params)` - handles tools/list method
- `(*Server) handle_tools_call(params)` - handles tools/call method

**Supported Methods**:
- `initialize` - returns server info and capabilities
- `notifications/initialized` - marks server as initialized (no response)
- `tools/list` - returns available tools
- `tools/call` - executes a tool

### [DOCU-024] MCP: Tool Definitions

**Package**: `internal/mcp`

**Types**:
- `ToolDefinition` - tool name, description, input schema
- `ToolHandler` - manages tool execution with search indexes
- `ContentBlock` - MCP content block (type: "text")

**Functions**:
- `NewToolHandler(db, ollama, vector, bm25, target) *ToolHandler` - creates handler

**Methods**:
- `(*ToolHandler) GetDefinitions() []ToolDefinition` - returns tool definitions
- `(*ToolHandler) Call(name, args) ([]ContentBlock, error)` - executes tool

**Available Tools**:

| Tool | Description |
|------|-------------|
| `docudocu_search` | Search documentation, returns top-k results with scores |
| `docudocu_get_context` | Get LLM-ready markdown context with citations |
| `docudocu_list_sources` | List available sources and their status |
| `docudocu_status` | Get detailed status of a documentation source |

### [DOCU-025] CLI: Serve Command

**Package**: `internal/commands`

**Functions**:
- `Serve(args []string)` - starts MCP server

**Behavior**:
1. Verify license
2. Load indexes for target (default: svelte)
3. Check Ollama availability
4. Start MCP server on stdio
5. Handle SIGTERM/SIGINT for graceful shutdown

**Logging**:
- All logs go to stderr (stdout is for MCP protocol)
- Uses `log.SetOutput(os.Stderr)`

---

## Step 8: Search Quality Improvements

Four techniques to improve search quality from 90% (36/40) to 100% (40/40) on stress tests.

### [DOCU-031] Search Quality: 90% → 100%

#### Technique 1: Vocabulary Coverage Check

**Package**: `internal/search`

**Methods**:
- `(*BM25Index) CheckTerms(terms []string) map[string]bool` - checks which query terms exist in the BM25 vocabulary

**Types**:
- `SearchMetadata` - contains `MissingTerms`, `FoundTerms`, `Confidence`, `OriginalQuery`, `CorrectedQuery`

**Methods**:
- `(*SearchMetadata) HasMissingTerms() bool` - returns true if any terms were not found
- `(*SearchMetadata) ConfidenceLevel() string` - returns confidence level

**Purpose**: Detect when query terms don't exist in indexed content. For "graphql integration", "graphql" doesn't exist in Svelte docs, so we can tell the user instead of returning noise.

#### Technique 2: Score Threshold + Gap Detection

**Package**: `internal/search`

**Constants**:
- `MIN_RESULT_SCORE = 0.15` - absolute minimum score to include a result
- `SCORE_GAP_THRESHOLD = 0.40` - cut results if score drops >60% from previous

**Functions**:
- `FilterByQuality(results []SearchResult) []SearchResult` - removes low-score results and detects score cliffs

**Purpose**: Filter out noise results. Test 8 results #6-9 (Edge, ISR, testing) have significantly lower scores. Gap detection cuts them off.

#### Technique 3: Multi-Term Balancing

**Package**: `internal/search`

**Constants**:
- `MIN_RESULTS_PER_TERM = 2` - minimum results to include per query term before filling by score

**Functions**:
- `find_all_matching_terms(result SearchResult, query_terms []string) []string` - returns all query terms that a result contains
- `balance_multi_term_results(results, query_terms, top_k) []SearchResult` - ensures each term gets minimum coverage using two-phase selection

**Algorithm**:
1. Group results by ALL terms they contain (not just primary)
2. Phase 1: Round-robin until each term has MIN_RESULTS_PER_TERM
3. Phase 2: Fill remaining slots with highest-scoring results

**Purpose**: For "$state $derived runes", ensure each term gets representation. Previously $derived dominated because it appeared more frequently.

#### Technique 4: Title/Heading Boost

**Package**: `internal/search`

**Constants**:
- `TITLE_BOOST_FACTOR = 1.3` - score multiplier for results with query terms in title/heading

**Functions**:
- `ApplyTitleBoost(results []SearchResult, query_terms []string) []SearchResult` - multiplies score for results where query terms appear in title or anchor

**Purpose**: For "store" query, "svelte/store module" gets boosted while "Hydration" (which only mentions store in passing) stays lower.

#### MCP Response Enhancements

**Package**: `internal/mcp`

**Changes to `search_all_targets`**:
- Now returns `([]SearchResult, SearchMetadata, error)`
- Checks vocabulary coverage across all targets
- Applies quality filtering with score threshold + gap detection
- Calculates confidence based on results and missing terms

**Changes to `handle_search` and `handle_get_context`**:
- Display warning when query terms are not found: "Note: No documentation found for: graphql"
- Display warning for low confidence: "Note: These results may not directly answer your query."

#### Expected Outcomes

| Test | Before | After | Technique |
|------|--------|-------|-----------|
| 3. Runes (`$state $derived runes`) | 4/5 | 5/5 | Multi-term balancing |
| 4. Store (`store`) | 4/5 | 5/5 | Title boost |
| 8. Non-existent (`graphql integration`) | 3/5 | 5/5 | Vocabulary check + score filtering |

**Target Score: 40/40 (100%)**
