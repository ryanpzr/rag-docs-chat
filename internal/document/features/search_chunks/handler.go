package searchchunks

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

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
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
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
