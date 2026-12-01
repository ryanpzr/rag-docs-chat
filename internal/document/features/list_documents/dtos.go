package listdocuments

import "time"

type DocumentResponse struct {
	ID         int64     `json:"id"`
	Filename   string    `json:"filename"`
	SizeBytes  int       `json:"size_bytes"`
	ChunkCount int       `json:"chunk_count"`
	CreatedAt  time.Time `json:"created_at"`
}

type ListResponse struct {
	// Documents is never nil, so an empty list is serialized as [].
	Documents []DocumentResponse `json:"documents"`
}
