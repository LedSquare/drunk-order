package errors

import (
	"bytes"
	"drunk-order/config"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
)

var (
	ErrStatus = "error"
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
		fmt.Printf("error handler: not client error: %+v", err)
		panic("error handler: not client error")
	}

	msg, ok := Registry[ae.Code()]
	if !ok {
		panic(fmt.Sprintf("unknown error code %s", ae.Code()))
	}
	res := M{"message": msg, "status": ErrStatus}
	if e.cfg.Env == config.EnvDev || e.cfg.Debug {
		res["debug"] = M{"error_code": ae.Code()}
	}

	// Заранее готовим буфер, чтобы не испортить ответ для клиента
	var resBuf bytes.Buffer
	if encErr := json.NewEncoder(&resBuf).Encode(res); encErr != nil {
		slog.Error("errors: encode failed", "err", encErr)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(ae.HTTPStatus())

	if _, writeErr := w.Write(resBuf.Bytes()); writeErr != nil {
		// Клиент отвалился или сеть упала
		slog.Error("errors: write failed (client likely gone)", "err", writeErr)
	}
}
