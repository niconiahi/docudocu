package search

import (
	"encoding/gob"
	"math"
	"os"
	"path/filepath"
	"sort"
)

const VECTOR_DIMENSION = 1536

type VectorItem struct {
	ChunkID string
	Vector  []float32
}

type VectorResult struct {
	ChunkID string
	Score   float32 // 0-1, higher is more similar
}

type VectorIndex struct {
	vectors map[string][]float32
}

func NewVectorIndex() *VectorIndex {
	return &VectorIndex{
		vectors: make(map[string][]float32),
	}
}

func (index *VectorIndex) Add(chunk_id string, vector []float32) error {
	index.vectors[chunk_id] = vector
	return nil
}

func (index *VectorIndex) AddBatch(items []VectorItem) error {
	for _, item := range items {
		index.vectors[item.ChunkID] = item.Vector
	}
	return nil
}

func (index *VectorIndex) Search(query []float32, top_k int) []VectorResult {
	if len(index.vectors) == 0 {
		return nil
	}

	type scored_item struct {
		chunk_id string
		score    float32
	}

	var results []scored_item

	for chunk_id, vector := range index.vectors {
		score := cosine_similarity(query, vector)
		results = append(results, scored_item{
			chunk_id: chunk_id,
			score:    score,
		})
	}

	// Sort by score descending
	sort.Slice(results, func(i, j int) bool {
		return results[i].score > results[j].score
	})

	// Take top_k
	if top_k > len(results) {
		top_k = len(results)
	}

	output := make([]VectorResult, top_k)
	for i := 0; i < top_k; i++ {
		output[i] = VectorResult{
			ChunkID: results[i].chunk_id,
			Score:   results[i].score,
		}
	}

	return output
}

func (index *VectorIndex) Delete(chunk_id string) error {
	delete(index.vectors, chunk_id)
	return nil
}

func (index *VectorIndex) Count() int {
	return len(index.vectors)
}

func (index *VectorIndex) Has(chunk_id string) bool {
	_, exists := index.vectors[chunk_id]
	return exists
}

func (index *VectorIndex) Clear() {
	index.vectors = make(map[string][]float32)
}

// Persistence

type vector_index_data struct {
	Vectors map[string][]float32
}

func (index *VectorIndex) Save(path string) error {
	if error := os.MkdirAll(filepath.Dir(path), 0755); error != nil {
		return error
	}

	file, error := os.Create(path)
	if error != nil {
		return error
	}
	defer file.Close()

	data := vector_index_data{
		Vectors: index.vectors,
	}

	encoder := gob.NewEncoder(file)
	return encoder.Encode(data)
}

func (index *VectorIndex) Load(path string) error {
	file, error := os.Open(path)
	if error != nil {
		if os.IsNotExist(error) {
			// No existing index, start fresh
			index.vectors = make(map[string][]float32)
			return nil
		}
		return error
	}
	defer file.Close()

	var data vector_index_data
	decoder := gob.NewDecoder(file)
	if error := decoder.Decode(&data); error != nil {
		return error
	}

	index.vectors = data.Vectors
	return nil
}

// Cosine similarity calculation

func cosine_similarity(a []float32, b []float32) float32 {
	if len(a) != len(b) {
		return 0
	}

	var dot_product float64
	var norm_a float64
	var norm_b float64

	for i := range a {
		dot_product += float64(a[i]) * float64(b[i])
		norm_a += float64(a[i]) * float64(a[i])
		norm_b += float64(b[i]) * float64(b[i])
	}

	if norm_a == 0 || norm_b == 0 {
		return 0
	}

	similarity := dot_product / (math.Sqrt(norm_a) * math.Sqrt(norm_b))

	// Normalize to 0-1 range (cosine similarity is -1 to 1)
	normalized := (similarity + 1) / 2

	return float32(normalized)
}
