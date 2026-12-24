package searchchunks_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	searchchunks "github.com/ryanpzr/rag-docs-chat/internal/document/features/search_chunks"
	"github.com/ryanpzr/rag-docs-chat/pkg/apperrors"
)

type fakeUsecase struct {
	got  *searchchunks.SearchRequest
	resp searchchunks.SearchResponse
	err  error
}

func (f *fakeUsecase) Search(_ context.Context, req searchchunks.SearchRequest) (searchchunks.SearchResponse, error) {
	f.got = &req
	return f.resp, f.err
}

func post(uc searchchunks.Usecase, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/search", strings.NewReader(body))
	searchchunks.NewHandler(uc).Search(w, req)
	return w
}

func TestHandler_DecodesRequestAndWritesResults(t *testing.T) {
	uc := &fakeUsecase{resp: searchchunks.SearchResponse{Results: []searchchunks.ResultResponse{
		{ChunkID: 1, DocumentID: 2, Filename: "a.md", ChunkIndex: 0, Content: "text", Score: 0.5},
	}}}

	w := post(uc, `{"query":"q","top_k":3,"document_ids":[2],"max_per_document":1}`)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"results":[{"chunk_id":1,"document_id":2,"filename":"a.md","chunk_index":0,"content":"text","score":0.5}]}`, w.Body.String())
	require.NotNil(t, uc.got)
	assert.Equal(t, "q", uc.got.Query)
	assert.Equal(t, 3, *uc.got.TopK)
	assert.Equal(t, []int64{2}, uc.got.DocumentIDs)
	assert.Equal(t, 1, *uc.got.MaxPerDocument)
}

func TestHandler_InvalidBody(t *testing.T) {
	cases := map[string]string{
		"empty":         "",
		"malformed":     `{"query":`,
		"wrong type":    `{"query":"q","top_k":"5"}`,
		"unknown field": `{"query":"q","topk":5}`,
		"trailing data": `{"query":"q"}{"query":"r"}`,
		"too large":     `{"query":"` + strings.Repeat("a", 65<<10) + `"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			uc := &fakeUsecase{}
			w := post(uc, body)
			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.JSONEq(t, `{"error":"invalid JSON body"}`, w.Body.String())
			assert.Nil(t, uc.got, "usecase is not called")
		})
	}
}

func TestHandler_UsecaseErrorIsMapped(t *testing.T) {
	uc := &fakeUsecase{err: apperrors.NewBadRequest("query is required")}

	w := post(uc, `{}`)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.JSONEq(t, `{"error":"query is required"}`, w.Body.String())
}

func TestHandler_InvalidUTF8(t *testing.T) {
	uc := &fakeUsecase{}

	w := post(uc, "{\"query\":\"caf\xe9\"}")

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.JSONEq(t, `{"error":"body must be valid UTF-8 text"}`, w.Body.String())
	assert.Nil(t, uc.got, "usecase is not called")
}
