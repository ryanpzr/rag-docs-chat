package ingestdocument_test

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ingestdocument "github.com/ryanpzr/rag-docs-chat/internal/document/features/ingest_document"
	"github.com/ryanpzr/rag-docs-chat/pkg/apperrors"
)

// fakeUsecase records its input and returns a canned result.
type fakeUsecase struct {
	got  *ingestdocument.IngestInput
	resp ingestdocument.DocumentResponse
	err  error
}

func (f *fakeUsecase) Ingest(_ context.Context, in ingestdocument.IngestInput) (ingestdocument.DocumentResponse, error) {
	f.got = &in
	return f.resp, f.err
}

func multipartRequest(t *testing.T, field, filename string, content []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile(field, filename)
	require.NoError(t, err)
	_, err = fw.Write(content)
	require.NoError(t, err)
	require.NoError(t, mw.Close())

	req := httptest.NewRequest(http.MethodPost, "/documents", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	return req
}

func serve(h *ingestdocument.Handler, req *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.Ingest(w, req)
	return w
}

func TestHandler_CreatedOnSuccess(t *testing.T) {
	uc := &fakeUsecase{resp: ingestdocument.DocumentResponse{
		ID: 7, Filename: "notes.md", SizeBytes: 5, ChunkCount: 1,
		CreatedAt: time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC),
	}}
	h := ingestdocument.NewHandler(uc, 1024)

	w := serve(h, multipartRequest(t, "file", "notes.md", []byte("hello")))

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.JSONEq(t, `{"id":7,"filename":"notes.md","size_bytes":5,"chunk_count":1,"created_at":"2026-11-26T12:00:00Z"}`, w.Body.String())
	require.NotNil(t, uc.got)
	assert.Equal(t, "notes.md", uc.got.Filename)
	assert.Equal(t, []byte("hello"), uc.got.Content)
}

func TestHandler_MissingFileField(t *testing.T) {
	uc := &fakeUsecase{}
	h := ingestdocument.NewHandler(uc, 1024)

	for name, req := range map[string]*http.Request{
		"wrong field":   multipartRequest(t, "document", "notes.md", []byte("hello")),
		"not multipart": httptest.NewRequest(http.MethodPost, "/documents", strings.NewReader("hello")),
	} {
		t.Run(name, func(t *testing.T) {
			w := serve(h, req)
			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.Contains(t, w.Body.String(), `\"file\" field`)
		})
	}
	assert.Nil(t, uc.got, "usecase is not called")
}

func TestHandler_BodyOverLimitIsTooLarge(t *testing.T) {
	uc := &fakeUsecase{}
	h := ingestdocument.NewHandler(uc, 10)

	// Larger than the limit plus the multipart overhead (1 MiB).
	w := serve(h, multipartRequest(t, "file", "big.txt", bytes.Repeat([]byte("a"), 2<<20)))

	assert.Equal(t, http.StatusRequestEntityTooLarge, w.Code)
	assert.Nil(t, uc.got)
}

func TestHandler_PassesOneByteOverLimitToUsecase(t *testing.T) {
	uc := &fakeUsecase{err: apperrors.NewPayloadTooLarge("file is too large")}
	h := ingestdocument.NewHandler(uc, 10)

	w := serve(h, multipartRequest(t, "file", "a.txt", bytes.Repeat([]byte("a"), 50)))

	assert.Equal(t, http.StatusRequestEntityTooLarge, w.Code)
	require.NotNil(t, uc.got)
	assert.Len(t, uc.got.Content, 11, "handler reads limit+1 bytes so the usecase can reject the file")
}

func TestHandler_UsecaseErrorIsMapped(t *testing.T) {
	uc := &fakeUsecase{err: apperrors.NewUnsupportedMediaType("only .txt and .md files are supported")}
	h := ingestdocument.NewHandler(uc, 1024)

	w := serve(h, multipartRequest(t, "file", "a.pdf", []byte("%PDF")))

	assert.Equal(t, http.StatusUnsupportedMediaType, w.Code)
	assert.JSONEq(t, `{"error":"only .txt and .md files are supported"}`, w.Body.String())
}
