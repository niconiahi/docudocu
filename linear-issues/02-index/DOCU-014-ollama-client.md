# [DOCU-014] Indexer: Ollama Embedding Client

## Summary

Implement HTTP client to generate embeddings via local Ollama instance.

## Context

Docudocu uses Ollama for local embedding generation. The client needs to:
- Connect to local Ollama
- Generate embeddings using configured model
- Handle batching for efficiency
- Support connection health checks

## Acceptance Criteria

- [ ] Connects to Ollama at configurable URL (default: `http://localhost:11434`)
- [ ] Uses `gte-Qwen2-1.5B-instruct` model by default
- [ ] Generates embeddings via `/api/embeddings` endpoint
- [ ] Supports batch embedding (multiple texts in sequence)
- [ ] Returns embedding vectors as `[]float32`
- [ ] Health check: verifies Ollama is running and model is available
- [ ] Handles errors gracefully:
  - Ollama not running
  - Model not pulled
  - Timeout
- [ ] Configurable timeout (default: 30s per embedding)

## Technical Notes

### Ollama API

```
POST http://localhost:11434/api/embeddings
Content-Type: application/json

{
  "model": "gte-Qwen2-1.5B-instruct",
  "prompt": "text to embed"
}

Response:
{
  "embedding": [0.123, -0.456, ...]
}
```

### Client Interface

```go
type EmbeddingClient interface {
    // Single embedding
    embed(ctx context.Context, text string) ([]float32, error)
    
    // Batch embedding (sequential, with progress)
    embed_batch(ctx context.Context, texts []string, progress func(i, total int)) ([][]float32, error)
    
    // Health check
    ping(ctx context.Context) error
    
    // Check if model is available
    has_model(ctx context.Context, model string) (bool, error)
}

type OllamaClient struct {
    base_url string
    model    string
    timeout  time.Duration
    client   *http.Client
}
```

### Configuration

```go
type OllamaConfig struct {
    BaseURL string        // "http://localhost:11434"
    Model   string        // "gte-Qwen2-1.5B-instruct"
    Timeout time.Duration // 30s
}
```

### Error Types

```go
var (
    ErrOllamaNotRunning = errors.New("ollama is not running")
    ErrModelNotFound    = errors.New("embedding model not found")
    ErrEmbeddingFailed  = errors.New("embedding generation failed")
)
```

## Sub-tasks

- [ ] Create `internal/embedding/` package
- [ ] Implement `OllamaClient` struct
- [ ] Implement `embed()` single embedding
- [ ] Implement `embed_batch()` with progress callback
- [ ] Implement `ping()` health check
- [ ] Implement `has_model()` model check
- [ ] Add configuration support
- [ ] Add unit tests with HTTP mock
- [ ] Add integration test with real Ollama (skippable)

## Out of Scope

- Ollama installation/setup (Docker handles this)
- Model pulling (separate concern)

## Labels

`indexer`, `embedding`, `ollama`

## Estimate

2-3 hours
