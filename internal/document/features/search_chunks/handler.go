package searchchunks

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"unicode/utf8"

	"github.com/ryanpzr/rag-docs-chat/pkg/apperrors"
	"github.com/ryanpzr/rag-docs-chat/pkg/httpjson"
)

const maxBodyBytes = 64 << 10

type Handler struct {
	usecase Usecase
}

func NewHandler(uc Usecase) *Handler {
	return &Handler{usecase: uc}
}

// Search handles POST /search with a JSON body.
func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err != nil {
		apperrors.HandleError(w, r, apperrors.NewBadRequest("invalid JSON body"))
		return
	}
	// Checked here because encoding/json silently replaces invalid bytes.
	if !utf8.Valid(body) {
		apperrors.HandleError(w, r, apperrors.NewBadRequest("body must be valid UTF-8 text"))
		return
	}

	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()

	var req SearchRequest
	if err := dec.Decode(&req); err != nil {
		apperrors.HandleError(w, r, apperrors.NewBadRequest("invalid JSON body"))
		return
	}
	// Reject anything after the object.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		apperrors.HandleError(w, r, apperrors.NewBadRequest("invalid JSON body"))
		return
	}

	resp, err := h.usecase.Search(r.Context(), req)
	if err != nil {
		apperrors.HandleError(w, r, err)
		return
	}
	httpjson.Write(w, http.StatusOK, resp)
}
