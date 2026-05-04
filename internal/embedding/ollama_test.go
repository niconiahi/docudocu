package embedding

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestNewOllamaClient_Defaults(test *testing.T) {
	client := NewOllamaClient()

	if client.URL() != DEFAULT_URL {
		test.Errorf("Expected URL %q, got %q", DEFAULT_URL, client.URL())
	}
	if client.Model() != DEFAULT_MODEL {
		test.Errorf("Expected model %q, got %q", DEFAULT_MODEL, client.Model())
	}
}

func TestNewOllamaClient_WithOptions(test *testing.T) {
	client := NewOllamaClient(
		WithURL("http://custom:1234"),
		WithModel("custom-model"),
		WithTimeout(60*time.Second),
	)

	if client.URL() != "http://custom:1234" {
		test.Errorf("Expected custom URL, got %q", client.URL())
	}
	if client.Model() != "custom-model" {
		test.Errorf("Expected custom model, got %q", client.Model())
	}
}

func TestEmbed_Success(test *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/api/embeddings" {
			test.Errorf("Unexpected path: %s", request.URL.Path)
		}
		if request.Method != "POST" {
			test.Errorf("Expected POST, got %s", request.Method)
		}

		// Generate fake embedding (1536 dimensions)
		embedding := make([]float32, 1536)
		for i := range embedding {
			embedding[i] = float32(i) * 0.001
		}

		response := embedding_response{Embedding: embedding}
		json.NewEncoder(writer).Encode(response)
	}))
	defer server.Close()

	client := NewOllamaClient(WithURL(server.URL))
	embedding, error := client.Embed(context.Background(), "test text")

	if error != nil {
		test.Fatalf("Embed failed: %v", error)
	}

	if len(embedding) != 1536 {
		test.Errorf("Expected 1536 dimensions, got %d", len(embedding))
	}
}

func TestEmbed_ModelNotFound(test *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	client := NewOllamaClient(WithURL(server.URL))
	_, error := client.Embed(context.Background(), "test")

	if error != ERROR_MODEL_NOT_FOUND {
		test.Errorf("Expected ERROR_MODEL_NOT_FOUND, got %v", error)
	}
}

func TestEmbed_ServerError(test *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.WriteHeader(http.StatusInternalServerError)
		writer.Write([]byte("internal error"))
	}))
	defer server.Close()

	client := NewOllamaClient(WithURL(server.URL))
	_, error := client.Embed(context.Background(), "test")

	if error == nil {
		test.Error("Expected error for server error")
	}
}

func TestEmbed_EmptyEmbedding(test *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		response := embedding_response{Embedding: []float32{}}
		json.NewEncoder(writer).Encode(response)
	}))
	defer server.Close()

	client := NewOllamaClient(WithURL(server.URL))
	_, error := client.Embed(context.Background(), "test")

	if error == nil {
		test.Error("Expected error for empty embedding")
	}
}

func TestEmbedBatch_Success(test *testing.T) {
	call_count := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		call_count++
		embedding := make([]float32, 1536)
		response := embedding_response{Embedding: embedding}
		json.NewEncoder(writer).Encode(response)
	}))
	defer server.Close()

	client := NewOllamaClient(WithURL(server.URL))

	texts := []string{"text1", "text2", "text3"}
	progress_calls := 0

	embeddings, error := client.EmbedBatch(context.Background(), texts, func(current, total int) {
		progress_calls++
	})

	if error != nil {
		test.Fatalf("EmbedBatch failed: %v", error)
	}

	if len(embeddings) != 3 {
		test.Errorf("Expected 3 embeddings, got %d", len(embeddings))
	}

	if call_count != 3 {
		test.Errorf("Expected 3 API calls, got %d", call_count)
	}

	// Progress should be called 4 times (0/3, 1/3, 2/3, 3/3)
	if progress_calls != 4 {
		test.Errorf("Expected 4 progress calls, got %d", progress_calls)
	}
}

func TestEmbedBatch_PartialFailure(test *testing.T) {
	call_count := 0
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		call_count++
		if call_count == 2 {
			writer.WriteHeader(http.StatusInternalServerError)
			return
		}
		embedding := make([]float32, 1536)
		response := embedding_response{Embedding: embedding}
		json.NewEncoder(writer).Encode(response)
	}))
	defer server.Close()

	client := NewOllamaClient(WithURL(server.URL))
	texts := []string{"text1", "text2", "text3"}

	_, error := client.EmbedBatch(context.Background(), texts, nil)

	if error == nil {
		test.Error("Expected error for partial failure")
	}
}

func TestPing_Success(test *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/api/tags" {
			test.Errorf("Expected /api/tags, got %s", request.URL.Path)
		}
		writer.WriteHeader(http.StatusOK)
		writer.Write([]byte(`{"models":[]}`))
	}))
	defer server.Close()

	client := NewOllamaClient(WithURL(server.URL))
	error := client.Ping(context.Background())

	if error != nil {
		test.Errorf("Ping failed: %v", error)
	}
}

func TestPing_ServerDown(test *testing.T) {
	client := NewOllamaClient(WithURL("http://localhost:99999"))
	error := client.Ping(context.Background())

	if error == nil {
		test.Error("Expected error for server down")
	}
}

func TestHasModel_Found(test *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		response := tags_response{
			Models: []model_info{
				{Name: "llama2:latest"},
				{Name: "gte-Qwen2-1.5B-instruct:latest"},
			},
		}
		json.NewEncoder(writer).Encode(response)
	}))
	defer server.Close()

	client := NewOllamaClient(WithURL(server.URL))
	has_model, error := client.HasModel(context.Background(), "gte-Qwen2-1.5B-instruct")

	if error != nil {
		test.Fatalf("HasModel failed: %v", error)
	}

	if !has_model {
		test.Error("Expected model to be found")
	}
}

func TestHasModel_NotFound(test *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		response := tags_response{
			Models: []model_info{
				{Name: "llama2:latest"},
			},
		}
		json.NewEncoder(writer).Encode(response)
	}))
	defer server.Close()

	client := NewOllamaClient(WithURL(server.URL))
	has_model, error := client.HasModel(context.Background(), "nonexistent-model")

	if error != nil {
		test.Fatalf("HasModel failed: %v", error)
	}

	if has_model {
		test.Error("Expected model to not be found")
	}
}

func TestHasModel_MatchesWithoutLatestSuffix(test *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		response := tags_response{
			Models: []model_info{
				{Name: "my-model:latest"},
			},
		}
		json.NewEncoder(writer).Encode(response)
	}))
	defer server.Close()

	client := NewOllamaClient(WithURL(server.URL))
	has_model, _ := client.HasModel(context.Background(), "my-model")

	if !has_model {
		test.Error("Expected to match model without :latest suffix")
	}
}

func TestEmbed_RequestBody(test *testing.T) {
	var received_request embedding_request

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		json.NewDecoder(request.Body).Decode(&received_request)

		embedding := make([]float32, 10)
		response := embedding_response{Embedding: embedding}
		json.NewEncoder(writer).Encode(response)
	}))
	defer server.Close()

	client := NewOllamaClient(WithURL(server.URL), WithModel("test-model"))
	client.Embed(context.Background(), "test text")

	if received_request.Model != "test-model" {
		test.Errorf("Expected model 'test-model', got %q", received_request.Model)
	}
	if received_request.Prompt != "test text" {
		test.Errorf("Expected prompt 'test text', got %q", received_request.Prompt)
	}
}
