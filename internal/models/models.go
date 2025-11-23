package models

import "time"

// Note represents a user note tied to a project.
type Note struct {
	ID        int64     `json:"id"`
	Project   string    `json:"project"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Tags      []string  `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
}

// RagDocument represents a stored document for retrieval.
type RagDocument struct {
	ID        int64     `json:"id"`
	Project   string    `json:"project"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

// RagChunk holds a chunk of a document along with its embedding.
type RagChunk struct {
	ID         int64     `json:"id"`
	DocumentID int64     `json:"document_id"`
	Project    string    `json:"project"`
	Index      int       `json:"index"`
	Content    string    `json:"content"`
	Embedding  []float32 `json:"embedding"`
	CreatedAt  time.Time `json:"created_at"`
}

// SimilarityResult represents a ranked chunk.
type SimilarityResult struct {
	Chunk      RagChunk `json:"chunk"`
	Score      float64  `json:"score"`
	DocumentID int64    `json:"document_id"`
}
