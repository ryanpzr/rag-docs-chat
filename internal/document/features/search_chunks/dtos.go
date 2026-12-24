package searchchunks

// SearchRequest is the body of POST /search. Only Query is required; the
// pointers tell an omitted number apart from zero.
type SearchRequest struct {
	Query          string  `json:"query"`
	TopK           *int    `json:"top_k"`
	DocumentIDs    []int64 `json:"document_ids"`
	MaxPerDocument *int    `json:"max_per_document"`
}

type ResultResponse struct {
	ChunkID    int64   `json:"chunk_id"`
	DocumentID int64   `json:"document_id"`
	Filename   string  `json:"filename"`
	ChunkIndex int     `json:"chunk_index"`
	Content    string  `json:"content"`
	Score      float64 `json:"score"`
}

type SearchResponse struct {
	// Results is never nil, so no matches are serialized as [].
	Results []ResultResponse `json:"results"`
}
