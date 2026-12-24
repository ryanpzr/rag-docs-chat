package searchchunks

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/ryanpzr/rag-docs-chat/internal/document/domain"
	"github.com/ryanpzr/rag-docs-chat/pkg/apperrors"
)

const (
	maxQueryChars  = 2000
	maxDocumentIDs = 100
)

// Limits bounds the number of results of a search.
type Limits struct {
	DefaultTopK int
	MaxTopK     int
}

type usecase struct {
	repo     Repository
	embedder Embedder
	limits   Limits
}

func NewUsecase(repo Repository, emb Embedder, limits Limits) Usecase {
	return &usecase{repo: repo, embedder: emb, limits: limits}
}

func (u *usecase) Search(ctx context.Context, req SearchRequest) (SearchResponse, error) {
	query := strings.TrimSpace(req.Query)
	params, err := u.validate(query, req)
	if err != nil {
		return SearchResponse{}, err
	}

	vector, err := u.embedder.EmbedQuery(ctx, query)
	if err != nil {
		return SearchResponse{}, apperrors.NewBadGateway("failed to generate embeddings", err)
	}
	if got, want := len(vector), u.embedder.Dimensions(); got != want {
		return SearchResponse{}, apperrors.NewInternal("failed to generate embeddings",
			fmt.Errorf("query embedding has %d dimensions, expected %d", got, want))
	}
	params.Embedding = vector

	chunks, err := u.repo.SearchSimilar(ctx, params)
	if err != nil {
		return SearchResponse{}, apperrors.NewInternal("failed to search documents", err)
	}

	resp := SearchResponse{Results: make([]ResultResponse, len(chunks))}
	for i, c := range chunks {
		resp.Results[i] = ResultResponse{
			ChunkID:    c.ChunkID,
			DocumentID: c.DocumentID,
			Filename:   c.Filename,
			ChunkIndex: c.ChunkIndex,
			Content:    c.Content,
			Score:      c.Score,
		}
	}
	return resp, nil
}

// validate checks the request and returns the search parameters, still
// without the embedding.
func (u *usecase) validate(query string, req SearchRequest) (domain.SearchParams, error) {
	fail := func(format string, args ...any) (domain.SearchParams, error) {
		return domain.SearchParams{}, apperrors.NewBadRequest(fmt.Sprintf(format, args...))
	}

	if query == "" {
		return fail("query is required")
	}
	if !utf8.ValidString(query) {
		return fail("query must be valid UTF-8 text")
	}
	if utf8.RuneCountInString(query) > maxQueryChars {
		return fail("query must have at most %d characters", maxQueryChars)
	}

	params := domain.SearchParams{TopK: u.limits.DefaultTopK}
	if req.TopK != nil {
		if *req.TopK < 1 || *req.TopK > u.limits.MaxTopK {
			return fail("top_k must be between 1 and %d", u.limits.MaxTopK)
		}
		params.TopK = *req.TopK
	}
	if req.MaxPerDocument != nil {
		if *req.MaxPerDocument < 1 {
			return fail("max_per_document must be at least 1")
		}
		params.MaxPerDocument = *req.MaxPerDocument
	}
	if len(req.DocumentIDs) > maxDocumentIDs {
		return fail("document_ids must have at most %d ids", maxDocumentIDs)
	}
	for _, id := range req.DocumentIDs {
		if id < 1 {
			return fail("document_ids must be positive")
		}
	}
	if len(req.DocumentIDs) > 0 {
		ids := slices.Clone(req.DocumentIDs)
		slices.Sort(ids)
		params.DocumentIDs = slices.Compact(ids)
	}
	return params, nil
}
