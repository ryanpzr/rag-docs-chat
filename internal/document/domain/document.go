package domain

import "time"

// Document is an ingested file.
type Document struct {
	ID        int64
	Filename  string
	Content   string
	SizeBytes int
	CreatedAt time.Time
}

// Chunk is a piece of a document together with its embedding.
type Chunk struct {
	Index     int
	Content   string
	Embedding []float32
}

// DocumentSummary is a document as shown in listings, without its content.
type DocumentSummary struct {
	ID         int64
	Filename   string
	SizeBytes  int
	ChunkCount int
	CreatedAt  time.Time
}

// SearchParams describes a similarity search over the stored chunks.
type SearchParams struct {
	Embedding []float32
	TopK      int
	// DocumentIDs restricts the search to these documents. Empty means all.
	DocumentIDs []int64
	// MaxPerDocument caps the chunks returned per document. 0 means no cap.
	MaxPerDocument int
}

// ScoredChunk is a chunk found by a similarity search.
type ScoredChunk struct {
	ChunkID    int64
	DocumentID int64
	Filename   string
	ChunkIndex int
	Content    string
	// Score is the cosine similarity to the query: higher is closer.
	Score float64
}
