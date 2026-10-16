package app

import (
	"context"
	"drunk-order/pkg/logger"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"
	"uuid"
)

const (
	HeaderRequestID     = "X-Request-ID"
	HeaderXForwardedFor = "X-Forwarded-For"
)

type ctxKeyRealIP struct{}
type ctxKeyRequestID struct{}

func realIPMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var ip string
		if xff := r.Header.Get(HeaderXForwardedFor); xff != "" {
			ips := strings.Split(xff, ",")
			ip = strings.TrimSpace(ips[0])
		}

		if ip == "" {
			ip = r.RemoteAddr
		}

		ctx := context.WithValue(r.Context(), ctxKeyRealIP{}, ip)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func requestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := r.Header.Get(HeaderRequestID)
		if reqID == "" {
			reqID = uuid.NewV7().String()
		}

		w.Header().Set(HeaderRequestID, reqID)

		ctx := context.WithValue(r.Context(), ctxKeyRequestID{}, reqID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func loggerMiddleware(factory logger.Factory) func(http.Handler) http.Handler {
	if factory == nil {
		factory = func(r *http.Request) (logger.LogCtx, error) {
			return &logger.BaseCtx{
				RequestID: r.Header.Get(HeaderRequestID),
				Method:    r.Method,
				Path:      r.URL.Path,
				TimeStart: time.Now(),
			}, nil
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			// если выше уже положили — уважаем, не перезаписываем
			if _, ok := logger.CurrentLogCtx(ctx); ok {
				next.ServeHTTP(w, r)
				return
			}

			lc, err := factory(r)
			if err != nil {
				slog.Error("logger middleware", "err", err)
				http.Error(w, "internal error", http.StatusInternalServerError)
				return
			}
			ctx = logger.WithLogCtx(ctx, lc)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				// Логируем панику со стеком.
				slog.Error("panic recovered",
					"err", rec,
					"method", r.Method,
					"path", r.URL.Path,
					"stack", string(debug.Stack()),
				)

				w.WriteHeader(http.StatusInternalServerError)
				http.Error(w, "Oops, some problem", http.StatusInternalServerError)
			}
		}()

		next.ServeHTTP(w, r)
	})
}
