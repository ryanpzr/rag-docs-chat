package listdocuments_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ryanpzr/rag-docs-chat/internal/document/domain"
	listdocuments "github.com/ryanpzr/rag-docs-chat/internal/document/features/list_documents"
	"github.com/ryanpzr/rag-docs-chat/pkg/apperrors"
)

type fakeRepo struct {
	docs []domain.DocumentSummary
	err  error
}

func (f *fakeRepo) ListSummaries(context.Context) ([]domain.DocumentSummary, error) {
	return f.docs, f.err
}

func TestList_MapsSummaries(t *testing.T) {
	created := time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)
	uc := listdocuments.NewUsecase(&fakeRepo{docs: []domain.DocumentSummary{
		{ID: 2, Filename: "b.md", SizeBytes: 20, ChunkCount: 3, CreatedAt: created},
		{ID: 1, Filename: "a.txt", SizeBytes: 10, ChunkCount: 1, CreatedAt: created},
	}})

	resp, err := uc.List(context.Background())

	require.NoError(t, err)
	assert.Equal(t, []listdocuments.DocumentResponse{
		{ID: 2, Filename: "b.md", SizeBytes: 20, ChunkCount: 3, CreatedAt: created},
		{ID: 1, Filename: "a.txt", SizeBytes: 10, ChunkCount: 1, CreatedAt: created},
	}, resp.Documents)
}

func TestList_EmptyIsSerializedAsArray(t *testing.T) {
	uc := listdocuments.NewUsecase(&fakeRepo{})

	resp, err := uc.List(context.Background())

	require.NoError(t, err)
	body, err := json.Marshal(resp)
	require.NoError(t, err)
	assert.JSONEq(t, `{"documents":[]}`, string(body))
}

func TestList_RepositoryFailureIsInternal(t *testing.T) {
	uc := listdocuments.NewUsecase(&fakeRepo{err: errors.New("connection refused")})

	_, err := uc.List(context.Background())

	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, http.StatusInternalServerError, appErr.Code)
	assert.NotContains(t, appErr.Message, "connection refused")
}
