package apperrors

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/ryanpzr/rag-docs-chat/pkg/httpjson"
)

// HandleError writes err as a JSON error response.
// Client errors (4xx) expose their message. Server errors (5xx) and unknown
// errors are logged with their cause; the client only gets the message,
// never database, driver or provider details.
func HandleError(w http.ResponseWriter, r *http.Request, err error) {
	var appErr *AppError
	if !errors.As(err, &appErr) {
		appErr = NewInternal("internal server error", err)
	}
	if appErr.Code >= http.StatusInternalServerError {
		slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	}
	httpjson.Write(w, appErr.Code, map[string]string{"error": appErr.Message})
}
