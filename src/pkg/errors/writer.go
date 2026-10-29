package errors

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"drunk-order/config"
)

const (
	ErrStatus = "error"

	msgInternal = "internal error"
)

type APIErrorWriter struct {
	cfg config.AppConfig
}

func NewAPIErrorWriter(cfg config.AppConfig) *APIErrorWriter {
	return &APIErrorWriter{cfg: cfg}
}

type M = map[string]any

func (e *APIErrorWriter) WriteError(w http.ResponseWriter, err error) {
	ae, ok := errors.AsType[AppError](err)
	if !ok {
		// Не наша ошибка: клиенту не показываем детали, разработчику — в лог.
		slog.Error("error writer: unhandled error", "err", err)
		e.write(w, http.StatusInternalServerError, M{"message": msgInternal, "status": ErrStatus})
		return
	}

	msg, ok := Registry[ae.Code()]
	if !ok {
		slog.Error("error writer: unknown error code", "code", ae.Code(), "err", err)
		e.write(w, http.StatusInternalServerError, M{"message": msgInternal, "status": ErrStatus})
		return
	}

	res := M{"message": msg, "status": ErrStatus}
	if e.cfg.Env == config.EnvDev || e.cfg.Debug {
		res["debug"] = M{"error_code": ae.Code()}
	}

	e.write(w, ae.HTTPStatus(), res)
}

func (e *APIErrorWriter) write(w http.ResponseWriter, status int, res M) {
	// Заранее готовим буфер, чтобы не испортить ответ для клиента
	var resBuf bytes.Buffer
	if err := json.NewEncoder(&resBuf).Encode(res); err != nil {
		slog.Error("errors: encode failed", "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if _, err := w.Write(resBuf.Bytes()); err != nil {
		// Клиент отвалился или сеть упала
		slog.Error("errors: write failed (client likely gone)", "err", err)
	}
}
