package searchchunks

import (
	"context"

	"github.com/ryanpzr/rag-docs-chat/internal/document/domain"
)

type Usecase interface {
	Search(ctx context.Context, req SearchRequest) (SearchResponse, error)
}

// Repository is the part of shared.Repository this feature needs.
type Repository interface {
	SearchSimilar(ctx context.Context, params domain.SearchParams) ([]domain.ScoredChunk, error)
}

// Embedder is the part of embedder.Embedder this feature needs.
type Embedder interface {
	EmbedQuery(ctx context.Context, text string) ([]float32, error)
	Dimensions() int
}
