package app

import (
	"context"
	"drunk-order/pkg/logger"
	"log/slog"
	"net/http"
	"time"
	"uuid"
)

const HeaderRequestID = "X-Request-ID"

type ctxKeyRequestID struct{}

func RequestIDMiddleware(next http.Handler) http.Handler {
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

func LoggerMiddleware(factory logger.Factory) func(http.Handler) http.Handler {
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
