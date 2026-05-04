package search

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestNewVectorIndex(test *testing.T) {
	index := NewVectorIndex()
	if index.Count() != 0 {
		test.Errorf("Expected empty index, got count %d", index.Count())
	}
}

func TestVectorIndex_Add(test *testing.T) {
	index := NewVectorIndex()
	vector := make([]float32, VECTOR_DIMENSION)
	vector[0] = 1.0

	error := index.Add("chunk1", vector)
	if error != nil {
		test.Fatalf("Add failed: %v", error)
	}

	if index.Count() != 1 {
		test.Errorf("Expected count 1, got %d", index.Count())
	}

	if !index.Has("chunk1") {
		test.Error("Expected chunk1 to exist")
	}
}

func TestVectorIndex_AddBatch(test *testing.T) {
	index := NewVectorIndex()

	items := []VectorItem{
		{ChunkID: "c1", Vector: make([]float32, VECTOR_DIMENSION)},
		{ChunkID: "c2", Vector: make([]float32, VECTOR_DIMENSION)},
		{ChunkID: "c3", Vector: make([]float32, VECTOR_DIMENSION)},
	}

	error := index.AddBatch(items)
	if error != nil {
		test.Fatalf("AddBatch failed: %v", error)
	}

	if index.Count() != 3 {
		test.Errorf("Expected count 3, got %d", index.Count())
	}
}

func TestVectorIndex_Delete(test *testing.T) {
	index := NewVectorIndex()
	index.Add("chunk1", make([]float32, VECTOR_DIMENSION))
	index.Add("chunk2", make([]float32, VECTOR_DIMENSION))

	index.Delete("chunk1")

	if index.Count() != 1 {
		test.Errorf("Expected count 1 after delete, got %d", index.Count())
	}

	if index.Has("chunk1") {
		test.Error("chunk1 should be deleted")
	}

	if !index.Has("chunk2") {
		test.Error("chunk2 should still exist")
	}
}

func TestVectorIndex_Clear(test *testing.T) {
	index := NewVectorIndex()
	index.Add("chunk1", make([]float32, VECTOR_DIMENSION))
	index.Add("chunk2", make([]float32, VECTOR_DIMENSION))

	index.Clear()

	if index.Count() != 0 {
		test.Errorf("Expected count 0 after clear, got %d", index.Count())
	}
}

func TestVectorIndex_Search_Basic(test *testing.T) {
	index := NewVectorIndex()

	// Create vectors: v1 and query are similar, v2 is different
	v1 := make([]float32, VECTOR_DIMENSION)
	v2 := make([]float32, VECTOR_DIMENSION)
	query := make([]float32, VECTOR_DIMENSION)

	// v1 and query point in same direction
	v1[0] = 1.0
	v1[1] = 0.5
	query[0] = 0.8
	query[1] = 0.4

	// v2 points in different direction
	v2[0] = -1.0
	v2[1] = 0.0

	index.Add("similar", v1)
	index.Add("different", v2)

	results := index.Search(query, 2)

	if len(results) != 2 {
		test.Fatalf("Expected 2 results, got %d", len(results))
	}

	// Most similar should be first
	if results[0].ChunkID != "similar" {
		test.Errorf("Expected 'similar' first, got %q", results[0].ChunkID)
	}

	// Scores should be in 0-1 range
	if results[0].Score < 0 || results[0].Score > 1 {
		test.Errorf("Score out of range: %f", results[0].Score)
	}
}

func TestVectorIndex_Search_TopK(test *testing.T) {
	index := NewVectorIndex()

	for i := 0; i < 10; i++ {
		v := make([]float32, VECTOR_DIMENSION)
		v[0] = float32(i)
		index.Add("chunk"+string(rune('0'+i)), v)
	}

	query := make([]float32, VECTOR_DIMENSION)
	query[0] = 5.0

	results := index.Search(query, 3)

	if len(results) != 3 {
		test.Errorf("Expected 3 results, got %d", len(results))
	}
}

func TestVectorIndex_Search_Empty(test *testing.T) {
	index := NewVectorIndex()
	query := make([]float32, VECTOR_DIMENSION)

	results := index.Search(query, 10)

	if results != nil && len(results) != 0 {
		test.Errorf("Expected empty results, got %d", len(results))
	}
}

func TestVectorIndex_Search_TopKLargerThanCount(test *testing.T) {
	index := NewVectorIndex()
	index.Add("c1", make([]float32, VECTOR_DIMENSION))
	index.Add("c2", make([]float32, VECTOR_DIMENSION))

	query := make([]float32, VECTOR_DIMENSION)
	results := index.Search(query, 100)

	if len(results) != 2 {
		test.Errorf("Expected 2 results (all available), got %d", len(results))
	}
}

func TestVectorIndex_SaveLoad(test *testing.T) {
	temp_dir := test.TempDir()
	path := filepath.Join(temp_dir, "vectors.gob")

	// Create and populate index
	index1 := NewVectorIndex()
	v1 := make([]float32, VECTOR_DIMENSION)
	v1[0] = 1.0
	v1[100] = 0.5
	index1.Add("chunk1", v1)

	v2 := make([]float32, VECTOR_DIMENSION)
	v2[0] = -1.0
	index1.Add("chunk2", v2)

	// Save
	error := index1.Save(path)
	if error != nil {
		test.Fatalf("Save failed: %v", error)
	}

	// Verify file exists
	if _, error := os.Stat(path); os.IsNotExist(error) {
		test.Fatal("Index file not created")
	}

	// Load into new index
	index2 := NewVectorIndex()
	error = index2.Load(path)
	if error != nil {
		test.Fatalf("Load failed: %v", error)
	}

	// Verify count
	if index2.Count() != 2 {
		test.Errorf("Expected count 2, got %d", index2.Count())
	}

	// Verify data integrity
	if !index2.Has("chunk1") || !index2.Has("chunk2") {
		test.Error("Chunks not loaded correctly")
	}
}

func TestVectorIndex_LoadNonExistent(test *testing.T) {
	index := NewVectorIndex()
	error := index.Load("/nonexistent/path/vectors.gob")

	if error != nil {
		test.Errorf("Load of nonexistent file should not error, got: %v", error)
	}

	if index.Count() != 0 {
		test.Errorf("Expected empty index, got count %d", index.Count())
	}
}

func TestCosineSimilarity_Identical(test *testing.T) {
	v := make([]float32, 100)
	v[0] = 1.0
	v[50] = 0.5

	similarity := cosine_similarity(v, v)

	// Identical vectors should have similarity of 1 (normalized from cosine 1.0)
	if math.Abs(float64(similarity)-1.0) > 0.001 {
		test.Errorf("Expected similarity ~1.0, got %f", similarity)
	}
}

func TestCosineSimilarity_Opposite(test *testing.T) {
	v1 := make([]float32, 100)
	v2 := make([]float32, 100)
	v1[0] = 1.0
	v2[0] = -1.0

	similarity := cosine_similarity(v1, v2)

	// Opposite vectors should have similarity of 0 (normalized from cosine -1.0)
	if math.Abs(float64(similarity)) > 0.001 {
		test.Errorf("Expected similarity ~0.0, got %f", similarity)
	}
}

func TestCosineSimilarity_Orthogonal(test *testing.T) {
	v1 := make([]float32, 100)
	v2 := make([]float32, 100)
	v1[0] = 1.0 // Points along x
	v2[1] = 1.0 // Points along y

	similarity := cosine_similarity(v1, v2)

	// Orthogonal vectors should have similarity of 0.5 (normalized from cosine 0.0)
	if math.Abs(float64(similarity)-0.5) > 0.001 {
		test.Errorf("Expected similarity ~0.5, got %f", similarity)
	}
}

func TestCosineSimilarity_EmptyVectors(test *testing.T) {
	v := make([]float32, 0)
	similarity := cosine_similarity(v, v)

	if similarity != 0 {
		test.Errorf("Expected 0 for empty vectors, got %f", similarity)
	}
}

func TestCosineSimilarity_ZeroVector(test *testing.T) {
	v1 := make([]float32, 100) // All zeros
	v2 := make([]float32, 100)
	v2[0] = 1.0

	similarity := cosine_similarity(v1, v2)

	if similarity != 0 {
		test.Errorf("Expected 0 for zero vector, got %f", similarity)
	}
}

func TestVectorIndex_Update(test *testing.T) {
	index := NewVectorIndex()

	v1 := make([]float32, VECTOR_DIMENSION)
	v1[0] = 1.0
	index.Add("chunk1", v1)

	// Update with new vector
	v2 := make([]float32, VECTOR_DIMENSION)
	v2[0] = -1.0
	index.Add("chunk1", v2)

	// Count should still be 1
	if index.Count() != 1 {
		test.Errorf("Expected count 1 after update, got %d", index.Count())
	}

	// Search should find the updated vector
	query := make([]float32, VECTOR_DIMENSION)
	query[0] = -1.0

	results := index.Search(query, 1)
	if len(results) != 1 {
		test.Fatal("Expected 1 result")
	}

	// Should have high similarity (updated vector points same direction as query)
	if results[0].Score < 0.9 {
		test.Errorf("Expected high similarity after update, got %f", results[0].Score)
	}
}
