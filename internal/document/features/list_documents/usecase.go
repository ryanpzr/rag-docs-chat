package listdocuments

import (
	"context"

	"github.com/ryanpzr/rag-docs-chat/pkg/apperrors"
)

type usecase struct {
	repo Repository
}

func NewUsecase(repo Repository) Usecase {
	return &usecase{repo: repo}
}

func (u *usecase) List(ctx context.Context) (ListResponse, error) {
	docs, err := u.repo.ListSummaries(ctx)
	if err != nil {
		return ListResponse{}, apperrors.NewInternal("failed to list documents", err)
	}
	out := ListResponse{Documents: make([]DocumentResponse, len(docs))}
	for i, d := range docs {
		out.Documents[i] = DocumentResponse{
			ID:         d.ID,
			Filename:   d.Filename,
			SizeBytes:  d.SizeBytes,
			ChunkCount: d.ChunkCount,
			CreatedAt:  d.CreatedAt,
		}
	}
	return out, nil
}
