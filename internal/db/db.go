package db

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/niconiahi/docudocu/internal/indexer"
	"github.com/niconiahi/docudocu/internal/storage"
	_ "modernc.org/sqlite"
)

type Database struct {
	conn *sql.DB
}

func Open() (*Database, error) {
	db_path := storage.DBPath()

	// Ensure directory exists
	if error := os.MkdirAll(filepath.Dir(db_path), 0755); error != nil {
		return nil, error
	}

	conn, error := sql.Open("sqlite", db_path)
	if error != nil {
		return nil, error
	}

	// Enable WAL mode for better concurrency
	_, error = conn.Exec("PRAGMA journal_mode=WAL")
	if error != nil {
		conn.Close()
		return nil, error
	}

	database := &Database{conn: conn}

	if error := database.migrate(); error != nil {
		conn.Close()
		return nil, error
	}

	return database, nil
}

func OpenMemory() (*Database, error) {
	conn, error := sql.Open("sqlite", ":memory:")
	if error != nil {
		return nil, error
	}

	database := &Database{conn: conn}

	if error := database.migrate(); error != nil {
		conn.Close()
		return nil, error
	}

	return database, nil
}

func (database *Database) Close() error {
	return database.conn.Close()
}

func (database *Database) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS index_state (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		target_id TEXT NOT NULL,
		version TEXT NOT NULL,
		content_hash TEXT NOT NULL,
		indexed_at DATETIME NOT NULL,
		chunk_count INTEGER,
		UNIQUE(target_id, version)
	);

	CREATE TABLE IF NOT EXISTS chunks (
		id TEXT PRIMARY KEY,
		target_id TEXT NOT NULL,
		version TEXT NOT NULL,
		file_path TEXT NOT NULL,
		heading_path TEXT,
		anchor TEXT,
		content TEXT NOT NULL,
		content_hash TEXT NOT NULL,
		has_code BOOLEAN DEFAULT FALSE,
		token_count INTEGER,
		embedded_at DATETIME,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_chunks_target ON chunks(target_id);
	CREATE INDEX IF NOT EXISTS idx_chunks_version ON chunks(target_id, version);
	CREATE INDEX IF NOT EXISTS idx_chunks_content_hash ON chunks(content_hash);
	CREATE INDEX IF NOT EXISTS idx_chunks_file ON chunks(target_id, version, file_path);
	`

	_, error := database.conn.Exec(schema)
	return error
}

// IndexState operations

type IndexState struct {
	ID          int64
	TargetID    string
	Version     string
	ContentHash string
	IndexedAt   time.Time
	ChunkCount  int
}

func (database *Database) GetIndexState(target_id string, version string) (*IndexState, error) {
	row := database.conn.QueryRow(`
		SELECT id, target_id, version, content_hash, indexed_at, chunk_count
		FROM index_state
		WHERE target_id = ? AND version = ?
	`, target_id, version)

	var state IndexState
	var indexed_at string

	error := row.Scan(&state.ID, &state.TargetID, &state.Version, &state.ContentHash, &indexed_at, &state.ChunkCount)
	if error == sql.ErrNoRows {
		return nil, nil
	}
	if error != nil {
		return nil, error
	}

	state.IndexedAt, _ = time.Parse(time.RFC3339, indexed_at)
	return &state, nil
}

func (database *Database) SaveIndexState(state *IndexState) error {
	_, error := database.conn.Exec(`
		INSERT INTO index_state (target_id, version, content_hash, indexed_at, chunk_count)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(target_id, version) DO UPDATE SET
			content_hash = excluded.content_hash,
			indexed_at = excluded.indexed_at,
			chunk_count = excluded.chunk_count
	`, state.TargetID, state.Version, state.ContentHash, state.IndexedAt.Format(time.RFC3339), state.ChunkCount)

	return error
}

// Chunk operations

type StoredChunk struct {
	ID          string
	TargetID    string
	Version     string
	FilePath    string
	HeadingPath []string
	Anchor      string
	Content     string
	ContentHash string
	HasCode     bool
	TokenCount  int
	EmbeddedAt  *time.Time
	CreatedAt   time.Time
}

func (database *Database) SaveChunk(chunk *indexer.Chunk) error {
	heading_path_json, error := json.Marshal(chunk.HeadingPath)
	if error != nil {
		return error
	}

	_, error = database.conn.Exec(`
		INSERT INTO chunks (id, target_id, version, file_path, heading_path, anchor, content, content_hash, has_code, token_count)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			content = excluded.content,
			content_hash = excluded.content_hash,
			has_code = excluded.has_code,
			token_count = excluded.token_count
	`, chunk.ID, chunk.TargetID, chunk.Version, chunk.FilePath, string(heading_path_json), chunk.Anchor, chunk.Content, chunk.ContentHash, chunk.HasCode, chunk.TokenCount)

	return error
}

func (database *Database) SaveChunks(chunks []indexer.Chunk) error {
	transaction, error := database.conn.Begin()
	if error != nil {
		return error
	}
	defer transaction.Rollback()

	statement, error := transaction.Prepare(`
		INSERT INTO chunks (id, target_id, version, file_path, heading_path, anchor, content, content_hash, has_code, token_count)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			content = excluded.content,
			content_hash = excluded.content_hash,
			has_code = excluded.has_code,
			token_count = excluded.token_count
	`)
	if error != nil {
		return error
	}
	defer statement.Close()

	for _, chunk := range chunks {
		heading_path_json, error := json.Marshal(chunk.HeadingPath)
		if error != nil {
			return error
		}

		_, error = statement.Exec(chunk.ID, chunk.TargetID, chunk.Version, chunk.FilePath, string(heading_path_json), chunk.Anchor, chunk.Content, chunk.ContentHash, chunk.HasCode, chunk.TokenCount)
		if error != nil {
			return error
		}
	}

	return transaction.Commit()
}

func (database *Database) GetChunk(id string) (*StoredChunk, error) {
	row := database.conn.QueryRow(`
		SELECT id, target_id, version, file_path, heading_path, anchor, content, content_hash, has_code, token_count, embedded_at, created_at
		FROM chunks
		WHERE id = ?
	`, id)

	return scan_chunk(row)
}

func (database *Database) GetChunksByVersion(target_id string, version string) ([]StoredChunk, error) {
	rows, error := database.conn.Query(`
		SELECT id, target_id, version, file_path, heading_path, anchor, content, content_hash, has_code, token_count, embedded_at, created_at
		FROM chunks
		WHERE target_id = ? AND version = ?
	`, target_id, version)
	if error != nil {
		return nil, error
	}
	defer rows.Close()

	var chunks []StoredChunk
	for rows.Next() {
		chunk, error := scan_chunk(rows)
		if error != nil {
			return nil, error
		}
		chunks = append(chunks, *chunk)
	}

	return chunks, rows.Err()
}

func (database *Database) GetChunkByContentHash(content_hash string) (*StoredChunk, error) {
	row := database.conn.QueryRow(`
		SELECT id, target_id, version, file_path, heading_path, anchor, content, content_hash, has_code, token_count, embedded_at, created_at
		FROM chunks
		WHERE content_hash = ?
		LIMIT 1
	`, content_hash)

	return scan_chunk(row)
}

func (database *Database) GetUnemedddedChunks(target_id string, version string) ([]StoredChunk, error) {
	rows, error := database.conn.Query(`
		SELECT id, target_id, version, file_path, heading_path, anchor, content, content_hash, has_code, token_count, embedded_at, created_at
		FROM chunks
		WHERE target_id = ? AND version = ? AND embedded_at IS NULL
	`, target_id, version)
	if error != nil {
		return nil, error
	}
	defer rows.Close()

	var chunks []StoredChunk
	for rows.Next() {
		chunk, error := scan_chunk(rows)
		if error != nil {
			return nil, error
		}
		chunks = append(chunks, *chunk)
	}

	return chunks, rows.Err()
}

func (database *Database) MarkChunkEmbedded(id string) error {
	_, error := database.conn.Exec(`
		UPDATE chunks SET embedded_at = ? WHERE id = ?
	`, time.Now().Format(time.RFC3339), id)
	return error
}

func (database *Database) DeleteChunksByVersion(target_id string, version string) error {
	_, error := database.conn.Exec(`
		DELETE FROM chunks WHERE target_id = ? AND version = ?
	`, target_id, version)
	return error
}

func (database *Database) CountChunks(target_id string, version string) (int, error) {
	row := database.conn.QueryRow(`
		SELECT COUNT(*) FROM chunks WHERE target_id = ? AND version = ?
	`, target_id, version)

	var count int
	error := row.Scan(&count)
	return count, error
}

// Scanner interface for both *sql.Row and *sql.Rows
type scanner interface {
	Scan(dest ...any) error
}

func scan_chunk(row scanner) (*StoredChunk, error) {
	var chunk StoredChunk
	var heading_path_json string
	var embedded_at_str sql.NullString
	var created_at_str string

	error := row.Scan(
		&chunk.ID,
		&chunk.TargetID,
		&chunk.Version,
		&chunk.FilePath,
		&heading_path_json,
		&chunk.Anchor,
		&chunk.Content,
		&chunk.ContentHash,
		&chunk.HasCode,
		&chunk.TokenCount,
		&embedded_at_str,
		&created_at_str,
	)
	if error == sql.ErrNoRows {
		return nil, nil
	}
	if error != nil {
		return nil, error
	}

	json.Unmarshal([]byte(heading_path_json), &chunk.HeadingPath)
	chunk.CreatedAt, _ = time.Parse(time.RFC3339, created_at_str)

	if embedded_at_str.Valid {
		t, _ := time.Parse(time.RFC3339, embedded_at_str.String)
		chunk.EmbeddedAt = &t
	}

	return &chunk, nil
}
