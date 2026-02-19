package scorer

import (
	"fmt"
	"math"
)

// EmbeddingFunc computes an embedding vector for a string.
type EmbeddingFunc func(text string) ([]float64, error)

// Similarity scores based on cosine similarity of embedding vectors.
type Similarity struct {
	Embed EmbeddingFunc
}

func NewSimilarity(embed EmbeddingFunc) *Similarity {
	return &Similarity{Embed: embed}
}

func (s *Similarity) Name() string { return "similarity" }

func (s *Similarity) Score(expected, actual string) (float64, error) {
	if s.Embed == nil {
		return 0, fmt.Errorf("similarity scorer: no embedding function provided")
	}
	vecA, err := s.Embed(expected)
	if err != nil {
		return 0, fmt.Errorf("similarity scorer: embedding expected: %w", err)
	}
	vecB, err := s.Embed(actual)
	if err != nil {
		return 0, fmt.Errorf("similarity scorer: embedding actual: %w", err)
	}
	if len(vecA) != len(vecB) {
		return 0, fmt.Errorf("similarity scorer: vector length mismatch: %d vs %d", len(vecA), len(vecB))
	}
	return cosineSimilarity(vecA, vecB), nil
}

func cosineSimilarity(a, b []float64) float64 {
	var dot, normA, normB float64
	for i := range a {
		dot += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	if normA == 0 || normB == 0 {
		return 0
	}
	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}
