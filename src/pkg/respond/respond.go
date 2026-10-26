package respond

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

const (
	InternalServerErrMsg = "internal server error"
)

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if v == nil {
		return
	}

	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("respond: encode failed", "err", err)
	}
}

func OK(w http.ResponseWriter, v any) {
	JSON(w, http.StatusOK, v)
}

func Created(w http.ResponseWriter, v any) {
	JSON(w, http.StatusCreated, v)
}

func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

type M = map[string]any

func Map(w http.ResponseWriter, status int, m M) {
	JSON(w, status, m)
}

func Error(w http.ResponseWriter, status int, msg string) {
	JSON(w, status, M{"message": msg})
}

func FatalError(w http.ResponseWriter) {
	Error(w, http.StatusInternalServerError, InternalServerErrMsg)
}

// Decode — читает JSON из тела запроса в v (структуру, мапу и т.п.).
func Decode(r *http.Request, v any, maxBytes ...int64) error {
	limit := int64(1 << 20)
	if len(maxBytes) > 0 && maxBytes[0] > 0 {
		limit = maxBytes[0]
	}

	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, limit))

	if err := dec.Decode(v); err != nil {
		return err
	}
	return nil
}
