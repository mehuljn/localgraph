package vector

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"

	"localgraph/internal/parser"
)

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name     string
		v1       []float32
		v2       []float32
		expected float32
	}{
		{"Identical vectors", []float32{1, 0}, []float32{1, 0}, 1.0},
		{"Orthogonal vectors", []float32{1, 0}, []float32{0, 1}, 0.0},
		{"Opposite vectors", []float32{1, 0}, []float32{-1, 0}, -1.0},
		{"Arbitrary vectors", []float32{3, 4}, []float32{4, 3}, 0.96},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			score := CosineSimilarity(tt.v1, tt.v2)
			if math.Abs(float64(score-tt.expected)) > 1e-4 {
				t.Errorf("Expected similarity %f, got %f", tt.expected, score)
			}
		})
	}
}

func TestOllamaEmbedder(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/embeddings" {
			t.Errorf("Unexpected path: %s", r.URL.Path)
		}
		if r.Method != "POST" {
			t.Errorf("Unexpected method: %s", r.Method)
		}

		var req struct {
			Model  string `json:"model"`
			Prompt string `json:"prompt"`
		}
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			t.Fatalf("Failed to decode request body: %v", err)
		}

		if req.Prompt != "hello world" {
			t.Errorf("Unexpected prompt: %s", req.Prompt)
		}

		response := map[string][]float32{
			"embedding": {0.1, 0.2, 0.3},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer mockServer.Close()

	embedder := NewOllamaEmbedder(mockServer.URL, "nomic-embed-text")
	vec, err := embedder.Embed("hello world")
	if err != nil {
		t.Fatalf("Embed returned error: %v", err)
	}

	expectedVec := []float32{0.1, 0.2, 0.3}
	if len(vec) != len(expectedVec) {
		t.Fatalf("Expected vec of length %d, got %d", len(expectedVec), len(vec))
	}
	for i, v := range vec {
		if v != expectedVec[i] {
			t.Errorf("Mismatch at index %d: expected %f, got %f", i, expectedVec[i], v)
		}
	}
}

func TestOpenAIEmbedder(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/embeddings" {
			t.Errorf("Unexpected path: %s", r.URL.Path)
		}
		if r.Method != "POST" {
			t.Errorf("Unexpected method: %s", r.Method)
		}

		type requestPayload struct {
			Input string `json:"input"`
			Model string `json:"model"`
		}
		var req requestPayload
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			t.Fatalf("Failed to decode request body: %v", err)
		}

		if req.Input != "hello world" {
			t.Errorf("Unexpected input: %s", req.Input)
		}

		type responsePayload struct {
			Data []struct {
				Embedding []float32 `json:"embedding"`
			} `json:"data"`
		}
		response := responsePayload{
			Data: []struct {
				Embedding []float32 `json:"embedding"`
			}{
				{Embedding: []float32{0.5, 0.6, 0.7}},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}))
	defer mockServer.Close()

	embedder := NewOpenAIEmbedder(mockServer.URL, "text-embedding-nomic-v1.5")
	vec, err := embedder.Embed("hello world")
	if err != nil {
		t.Fatalf("Embed returned error: %v", err)
	}

	expectedVec := []float32{0.5, 0.6, 0.7}
	if len(vec) != len(expectedVec) {
		t.Fatalf("Expected vec of length %d, got %d", len(expectedVec), len(vec))
	}
	for i, v := range vec {
		if v != expectedVec[i] {
			t.Errorf("Mismatch at index %d: expected %f, got %f", i, expectedVec[i], v)
		}
	}
}

func TestSearchAndRankNodes(t *testing.T) {
	nodes := []parser.Node{
		{ID: "node1", Name: "func1", Embedding: []float32{1, 0, 0}},
		{ID: "node2", Name: "func2", Embedding: []float32{0, 1, 0}},
		{ID: "node3", Name: "func3", Embedding: []float32{0, 0, 1}},
	}

	queryVec := []float32{0.9, 0.1, 0}

	results := RankNodes(nodes, queryVec, 2)

	if len(results) != 2 {
		t.Fatalf("Expected 2 search results, got %d", len(results))
	}

	if results[0].Node.ID != "node1" {
		t.Errorf("Expected closest node to be node1, got %s", results[0].Node.ID)
	}
	if results[1].Node.ID != "node2" {
		t.Errorf("Expected second closest node to be node2, got %s", results[1].Node.ID)
	}

	if results[0].Score < results[1].Score {
		t.Errorf("Results are not sorted by score descending: %f < %f", results[0].Score, results[1].Score)
	}
}
