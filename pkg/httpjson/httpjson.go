// Package httpjson writes JSON HTTP responses.
package httpjson

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

// Write writes v as a JSON response with the given status code.
func Write(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("encode response", "err", err)
	}
}
