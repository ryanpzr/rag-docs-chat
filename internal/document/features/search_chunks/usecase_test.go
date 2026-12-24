package searchchunks_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ryanpzr/rag-docs-chat/internal/document/domain"
	searchchunks "github.com/ryanpzr/rag-docs-chat/internal/document/features/search_chunks"
	"github.com/ryanpzr/rag-docs-chat/pkg/apperrors"
)

type fakeEmbedder struct {
	vector  []float32
	err     error
	queries []string
}

func (f *fakeEmbedder) EmbedQuery(_ context.Context, text string) ([]float32, error) {
	f.queries = append(f.queries, text)
	return f.vector, f.err
}

func (f *fakeEmbedder) Dimensions() int { return 3 }

type fakeRepo struct {
	chunks []domain.ScoredChunk
	err    error
	got    *domain.SearchParams
}

func (f *fakeRepo) SearchSimilar(_ context.Context, p domain.SearchParams) ([]domain.ScoredChunk, error) {
	f.got = &p
	return f.chunks, f.err
}

type deps struct {
	repo *fakeRepo
	emb  *fakeEmbedder
	uc   searchchunks.Usecase
}

func newDeps() deps {
	d := deps{repo: &fakeRepo{}, emb: &fakeEmbedder{vector: []float32{1, 2, 3}}}
	d.uc = searchchunks.NewUsecase(d.repo, d.emb, searchchunks.Limits{DefaultTopK: 5, MaxTopK: 20})
	return d
}

func intPtr(n int) *int { return &n }

func assertAppError(t *testing.T, err error, code int) *apperrors.AppError {
	t.Helper()
	var appErr *apperrors.AppError
	require.ErrorAs(t, err, &appErr)
	assert.Equal(t, code, appErr.Code)
	return appErr
}

func TestSearch_AppliesDefaultsAndMapsResults(t *testing.T) {
	d := newDeps()
	d.repo.chunks = []domain.ScoredChunk{
		{ChunkID: 9, DocumentID: 2, Filename: "a.md", ChunkIndex: 1, Content: "text", Score: 0.8},
	}

	resp, err := d.uc.Search(context.Background(), searchchunks.SearchRequest{Query: "  what is rag?  "})

	require.NoError(t, err)
	assert.Equal(t, []string{"what is rag?"}, d.emb.queries, "the trimmed query is embedded")
	assert.Equal(t, &domain.SearchParams{Embedding: []float32{1, 2, 3}, TopK: 5}, d.repo.got)
	assert.Equal(t, []searchchunks.ResultResponse{
		{ChunkID: 9, DocumentID: 2, Filename: "a.md", ChunkIndex: 1, Content: "text", Score: 0.8},
	}, resp.Results)
}

func TestSearch_PassesOptionsAndDeduplicatesIDs(t *testing.T) {
	d := newDeps()
	ids := []int64{3, 1, 3}

	_, err := d.uc.Search(context.Background(), searchchunks.SearchRequest{
		Query: "q", TopK: intPtr(20), DocumentIDs: ids, MaxPerDocument: intPtr(2),
	})

	require.NoError(t, err)
	assert.Equal(t, 20, d.repo.got.TopK)
	assert.Equal(t, 2, d.repo.got.MaxPerDocument)
	assert.Equal(t, []int64{1, 3}, d.repo.got.DocumentIDs)
	assert.Equal(t, []int64{3, 1, 3}, ids, "the request is not modified")
}

func TestSearch_NoResultsIsAnEmptyArray(t *testing.T) {
	d := newDeps()

	resp, err := d.uc.Search(context.Background(), searchchunks.SearchRequest{Query: "q"})

	require.NoError(t, err)
	body, err := json.Marshal(resp)
	require.NoError(t, err)
	assert.JSONEq(t, `{"results":[]}`, string(body))
}

func TestSearch_AcceptsQueryAtTheLimit(t *testing.T) {
	d := newDeps()

	_, err := d.uc.Search(context.Background(), searchchunks.SearchRequest{Query: strings.Repeat("ç", 2000)})

	assert.NoError(t, err, "the limit counts characters, not bytes")
}

func TestSearch_ValidationErrors(t *testing.T) {
	tooManyIDs := make([]int64, 101)
	for i := range tooManyIDs {
		tooManyIDs[i] = int64(i + 1)
	}
	cases := []struct {
		name string
		req  searchchunks.SearchRequest
	}{
		{"missing query", searchchunks.SearchRequest{}},
		{"blank query", searchchunks.SearchRequest{Query: " \n\t "}},
		{"query too long", searchchunks.SearchRequest{Query: strings.Repeat("a", 2001)}},
		{"invalid UTF-8", searchchunks.SearchRequest{Query: "\xff"}},
		{"top_k zero", searchchunks.SearchRequest{Query: "q", TopK: intPtr(0)}},
		{"top_k too large", searchchunks.SearchRequest{Query: "q", TopK: intPtr(21)}},
		{"max_per_document zero", searchchunks.SearchRequest{Query: "q", MaxPerDocument: intPtr(0)}},
		{"non-positive id", searchchunks.SearchRequest{Query: "q", DocumentIDs: []int64{1, 0}}},
		{"too many ids", searchchunks.SearchRequest{Query: "q", DocumentIDs: tooManyIDs}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := newDeps()
			_, err := d.uc.Search(context.Background(), tc.req)
			assertAppError(t, err, http.StatusBadRequest)
			assert.Empty(t, d.emb.queries, "nothing is embedded for invalid input")
			assert.Nil(t, d.repo.got)
		})
	}
}

func TestSearch_EmbedderFailureIsBadGateway(t *testing.T) {
	d := newDeps()
	d.emb.err = errors.New("connection refused")

	_, err := d.uc.Search(context.Background(), searchchunks.SearchRequest{Query: "q"})

	assertAppError(t, err, http.StatusBadGateway)
	assert.Nil(t, d.repo.got)
}

func TestSearch_WrongDimensionIsInternal(t *testing.T) {
	d := newDeps()
	d.emb.vector = []float32{1}

	_, err := d.uc.Search(context.Background(), searchchunks.SearchRequest{Query: "q"})

	assertAppError(t, err, http.StatusInternalServerError)
	assert.Nil(t, d.repo.got)
}

func TestSearch_RepositoryFailureIsInternal(t *testing.T) {
	d := newDeps()
	d.repo.err = errors.New(`relation "chunks" does not exist`)

	_, err := d.uc.Search(context.Background(), searchchunks.SearchRequest{Query: "q"})

	appErr := assertAppError(t, err, http.StatusInternalServerError)
	assert.NotContains(t, appErr.Message, "relation")
}
