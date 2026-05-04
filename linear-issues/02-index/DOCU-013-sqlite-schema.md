# [DOCU-013] Indexer: SQLite Database Schema

## Summary

Define and implement the SQLite schema for storing pages, chunks, and metadata.

## Context

All structured data (pages, chunks, metadata) is stored in SQLite for durability and queryability. Embeddings are stored separately in the vector index.

## Acceptance Criteria

- [ ] Create database at `~/.docudocu/db/docudocu.sqlite`
- [ ] Schema migrations on startup
- [ ] Tables: sources, snapshots, pages, chunks
- [ ] Indexes for common queries
- [ ] Helper functions for CRUD operations

## Schema

```sql
CREATE TABLE sources (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    feed_url TEXT NOT NULL,
    current_snapshot_id TEXT,
    updated_at DATETIME
);

CREATE TABLE snapshots (
    id TEXT PRIMARY KEY,
    source_id TEXT NOT NULL REFERENCES sources(id),
    fetched_at DATETIME NOT NULL,
    content_hash TEXT NOT NULL,
    size_bytes INTEGER,
    page_count INTEGER,
    chunk_count INTEGER,
    indexed_at DATETIME,
    UNIQUE(source_id, content_hash)
);

CREATE TABLE pages (
    id TEXT PRIMARY KEY,
    snapshot_id TEXT NOT NULL REFERENCES snapshots(id),
    source_id TEXT NOT NULL,
    canonical_path TEXT NOT NULL,
    title TEXT,
    breadcrumb TEXT, -- JSON array
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE chunks (
    id TEXT PRIMARY KEY,
    page_id TEXT NOT NULL REFERENCES pages(id),
    snapshot_id TEXT NOT NULL REFERENCES snapshots(id),
    source_id TEXT NOT NULL,
    heading_path TEXT, -- JSON array
    anchor TEXT,
    content TEXT NOT NULL,
    content_hash TEXT NOT NULL,
    has_code BOOLEAN DEFAULT FALSE,
    token_count INTEGER,
    embedded_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_chunks_source ON chunks(source_id);
CREATE INDEX idx_chunks_snapshot ON chunks(snapshot_id);
CREATE INDEX idx_chunks_content_hash ON chunks(content_hash);
```

## Technical Notes

```go
type ChunkStore interface {
    // Sources
    upsert_source(source Source) error
    get_source(id string) (*Source, error)
    list_sources() ([]Source, error)
    
    // Snapshots
    create_snapshot(snapshot Snapshot) error
    get_snapshot(id string) (*Snapshot, error)
    list_snapshots(source_id string) ([]Snapshot, error)
    
    // Chunks
    insert_chunks(chunks []Chunk) error
    get_chunk(id string) (*Chunk, error)
    get_chunks(ids []string) ([]Chunk, error)
    get_chunks_by_snapshot(snapshot_id string) ([]Chunk, error)
    find_by_content_hash(hash string) (*Chunk, error)
    delete_by_snapshot(snapshot_id string) error
}
```

## Dependencies

- DOCU-005 (data directory structure)

## Labels

`indexer`, `storage`, `sqlite`

## Estimate

3-4 hours
