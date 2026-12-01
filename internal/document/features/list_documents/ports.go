package listdocuments

import (
	"context"

	"github.com/ryanpzr/rag-docs-chat/internal/document/domain"
)

type Usecase interface {
	List(ctx context.Context) (ListResponse, error)
}

// Repository is the part of shared.Repository this feature needs.
type Repository interface {
	ListSummaries(ctx context.Context) ([]domain.DocumentSummary, error)
}
