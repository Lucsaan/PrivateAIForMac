package rag

import (
	"math"
	"sort"

	"memory-api/internal/models"
)

// CosineSimilarity computes cosine similarity between two vectors.
func CosineSimilarity(a, b []float32) float64 {
	if len(a) == 0 || len(b) == 0 || len(a) != len(b) {
		return -1
	}

	var dot, normA, normB float64
	for i := 0; i < len(a); i++ {
		av := float64(a[i])
		bv := float64(b[i])
		dot += av * bv
		normA += av * av
		normB += bv * bv
	}

	if normA == 0 || normB == 0 {
		return -1
	}

	return dot / (math.Sqrt(normA) * math.Sqrt(normB))
}

// RankBySimilarity sorts and returns the top K chunks by cosine similarity.
func RankBySimilarity(chunks []models.RagChunk, queryVec []float32, topK int) []models.SimilarityResult {
	if topK <= 0 {
		topK = 5
	}

	results := make([]models.SimilarityResult, 0, len(chunks))
	for _, chunk := range chunks {
		score := CosineSimilarity(chunk.Embedding, queryVec)
		if score < 0 {
			continue
		}
		results = append(results, models.SimilarityResult{
			Chunk:      chunk,
			Score:      score,
			DocumentID: chunk.DocumentID,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if len(results) > topK {
		results = results[:topK]
	}

	return results
}
