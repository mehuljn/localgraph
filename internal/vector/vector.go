package vector

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"sort"
	"time"

	"localgraph/internal/parser"
)

// Embedder defines the contract for generating vector embeddings
type Embedder interface {
	Embed(text string) ([]float32, error)
}

// OllamaEmbedder implements the Embedder interface using a local Ollama API
type OllamaEmbedder struct {
	apiURL string
	model  string
	client *http.Client
}

// NewOllamaEmbedder creates a new OllamaEmbedder instance
func NewOllamaEmbedder(apiURL, model string) *OllamaEmbedder {
	return &OllamaEmbedder{
		apiURL: apiURL,
		model:  model,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

// Embed generates an embedding for the given text by calling the local Ollama API
func (oe *OllamaEmbedder) Embed(text string) ([]float32, error) {
	requestBody, err := json.Marshal(map[string]string{
		"model":  oe.model,
		"prompt": text,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	endpoint := fmt.Sprintf("%s/api/embeddings", oe.apiURL)
	resp, err := oe.client.Post(endpoint, "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ollama server: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ollama server returned non-200 status code: %d", resp.StatusCode)
	}

	var responseBody struct {
		Embedding []float32 `json:"embedding"`
	}
	err = json.NewDecoder(resp.Body).Decode(&responseBody)
	if err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return responseBody.Embedding, nil
}

// OpenAIEmbedder implements the Embedder interface using OpenAI-compatible endpoints (like LM Studio, LocalAI, vLLM)
type OpenAIEmbedder struct {
	apiURL string
	model  string
	client *http.Client
}

// NewOpenAIEmbedder creates a new OpenAIEmbedder instance
func NewOpenAIEmbedder(apiURL, model string) *OpenAIEmbedder {
	return &OpenAIEmbedder{
		apiURL: apiURL,
		model:  model,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

// Embed generates an embedding using OpenAI /v1/embeddings specification
func (oe *OpenAIEmbedder) Embed(text string) ([]float32, error) {
	type requestPayload struct {
		Input string `json:"input"`
		Model string `json:"model"`
	}
	requestBody, err := json.Marshal(requestPayload{
		Input: text,
		Model: oe.model,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	endpoint := fmt.Sprintf("%s/v1/embeddings", oe.apiURL)
	resp, err := oe.client.Post(endpoint, "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to local embedding server: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("embedding server returned non-200 status code: %d", resp.StatusCode)
	}

	type responsePayload struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	var responseBody responsePayload
	err = json.NewDecoder(resp.Body).Decode(&responseBody)
	if err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(responseBody.Data) == 0 {
		return nil, fmt.Errorf("received empty embeddings array from server")
	}

	return responseBody.Data[0].Embedding, nil
}

// CosineSimilarity computes the similarity score between two float32 vectors
func CosineSimilarity(v1, v2 []float32) float32 {
	if len(v1) == 0 || len(v2) == 0 || len(v1) != len(v2) {
		return 0.0
	}

	var dotProduct, m1, m2 float64
	for i := range v1 {
		dotProduct += float64(v1[i]) * float64(v2[i])
		m1 += float64(v1[i]) * float64(v1[i])
		m2 += float64(v2[i]) * float64(v2[i])
	}

	if m1 == 0.0 || m2 == 0.0 {
		return 0.0
	}

	return float32(dotProduct / (math.Sqrt(m1) * math.Sqrt(m2)))
}

// SearchResult bundles a matched node with its cosine similarity score
type SearchResult struct {
	Node  parser.Node
	Score float32
}

// RankNodes scores nodes against a query vector and returns the top matches sorted descending
func RankNodes(nodes []parser.Node, queryVec []float32, limit int) []SearchResult {
	var results []SearchResult

	for _, node := range nodes {
		if len(node.Embedding) == 0 {
			continue
		}
		score := CosineSimilarity(queryVec, node.Embedding)
		results = append(results, SearchResult{
			Node:  node,
			Score: score,
		})
	}

	// Sort by score in descending order
	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if len(results) > limit {
		results = results[:limit]
	}

	return results
}
