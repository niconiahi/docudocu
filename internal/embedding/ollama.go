package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	DEFAULT_URL     = "http://localhost:11434"
	DEFAULT_MODEL   = "rjmalagon/gte-qwen2-1.5b-instruct-embed-f16"
	DEFAULT_TIMEOUT = 30 * time.Second
)

var (
	ERROR_OLLAMA_NOT_RUNNING = errors.New("ollama is not running")
	ERROR_MODEL_NOT_FOUND    = errors.New("embedding model not found")
	ERROR_EMBEDDING_FAILED   = errors.New("embedding generation failed")
)

type OllamaClient struct {
	url     string
	model   string
	timeout time.Duration
	client  *http.Client
}

type OllamaOption func(*OllamaClient)

func WithURL(url string) OllamaOption {
	return func(client *OllamaClient) {
		client.url = url
	}
}

func WithModel(model string) OllamaOption {
	return func(client *OllamaClient) {
		client.model = model
	}
}

func WithTimeout(timeout time.Duration) OllamaOption {
	return func(client *OllamaClient) {
		client.timeout = timeout
	}
}

func NewOllamaClient(options ...OllamaOption) *OllamaClient {
	client := &OllamaClient{
		url:     DEFAULT_URL,
		model:   DEFAULT_MODEL,
		timeout: DEFAULT_TIMEOUT,
	}

	for _, option := range options {
		option(client)
	}

	client.client = &http.Client{
		Timeout: client.timeout,
	}

	return client
}

type embedding_request struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
}

type embedding_response struct {
	Embedding []float32 `json:"embedding"`
}

func (client *OllamaClient) Embed(context context.Context, text string) ([]float32, error) {
	request_body := embedding_request{
		Model:  client.model,
		Prompt: text,
	}

	body_bytes, error := json.Marshal(request_body)
	if error != nil {
		return nil, error
	}

	request, error := http.NewRequestWithContext(context, "POST", client.url+"/api/embeddings", bytes.NewReader(body_bytes))
	if error != nil {
		return nil, error
	}
	request.Header.Set("Content-Type", "application/json")

	response, error := client.client.Do(request)
	if error != nil {
		return nil, fmt.Errorf("%w: %v", ERROR_OLLAMA_NOT_RUNNING, error)
	}
	defer response.Body.Close()

	if response.StatusCode == http.StatusNotFound {
		return nil, ERROR_MODEL_NOT_FOUND
	}

	if response.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(response.Body)
		return nil, fmt.Errorf("%w: status %d, body: %s", ERROR_EMBEDDING_FAILED, response.StatusCode, string(body))
	}

	var result embedding_response
	if error := json.NewDecoder(response.Body).Decode(&result); error != nil {
		return nil, fmt.Errorf("%w: failed to decode response: %v", ERROR_EMBEDDING_FAILED, error)
	}

	if len(result.Embedding) == 0 {
		return nil, fmt.Errorf("%w: empty embedding returned", ERROR_EMBEDDING_FAILED)
	}

	return result.Embedding, nil
}

type ProgressFunc func(current int, total int)

func (client *OllamaClient) EmbedBatch(context context.Context, texts []string, progress ProgressFunc) ([][]float32, error) {
	embeddings := make([][]float32, len(texts))

	for i, text := range texts {
		if progress != nil {
			progress(i, len(texts))
		}

		embedding, error := client.Embed(context, text)
		if error != nil {
			return nil, fmt.Errorf("failed to embed text %d: %w", i, error)
		}

		embeddings[i] = embedding
	}

	if progress != nil {
		progress(len(texts), len(texts))
	}

	return embeddings, nil
}

func (client *OllamaClient) Ping(context context.Context) error {
	request, error := http.NewRequestWithContext(context, "GET", client.url+"/api/tags", nil)
	if error != nil {
		return error
	}

	response, error := client.client.Do(request)
	if error != nil {
		return fmt.Errorf("%w: %v", ERROR_OLLAMA_NOT_RUNNING, error)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%w: status %d", ERROR_OLLAMA_NOT_RUNNING, response.StatusCode)
	}

	return nil
}

type tags_response struct {
	Models []model_info `json:"models"`
}

type model_info struct {
	Name string `json:"name"`
}

func (client *OllamaClient) HasModel(context context.Context, model string) (bool, error) {
	request, error := http.NewRequestWithContext(context, "GET", client.url+"/api/tags", nil)
	if error != nil {
		return false, error
	}

	response, error := client.client.Do(request)
	if error != nil {
		return false, fmt.Errorf("%w: %v", ERROR_OLLAMA_NOT_RUNNING, error)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return false, fmt.Errorf("%w: status %d", ERROR_OLLAMA_NOT_RUNNING, response.StatusCode)
	}

	var result tags_response
	if error := json.NewDecoder(response.Body).Decode(&result); error != nil {
		return false, error
	}

	for _, m := range result.Models {
		// Model names can have :latest suffix
		if m.Name == model || m.Name == model+":latest" {
			return true, nil
		}
	}

	return false, nil
}

func (client *OllamaClient) Model() string {
	return client.model
}

func (client *OllamaClient) URL() string {
	return client.url
}
