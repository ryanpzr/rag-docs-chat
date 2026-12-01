package listdocuments

import (
	"net/http"

	"github.com/ryanpzr/rag-docs-chat/pkg/apperrors"
	"github.com/ryanpzr/rag-docs-chat/pkg/httpjson"
)

type Handler struct {
	usecase Usecase
}

func NewHandler(uc Usecase) *Handler {
	return &Handler{usecase: uc}
}

// List handles GET /documents.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	resp, err := h.usecase.List(r.Context())
	if err != nil {
		apperrors.HandleError(w, r, err)
		return
	}
	httpjson.Write(w, http.StatusOK, resp)
}
