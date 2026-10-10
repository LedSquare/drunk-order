package logger

import (
	"net/http"
	"time"
	"uuid"
)

type Factory func(r *http.Request) LogCtx

func NewMiddleware(factory Factory) func(http.Handler) http.Handler {
	if factory == nil {
		factory = func(r *http.Request) LogCtx {
			return &BaseCtx{
				RequestID: uuid.New().String(),
				Method:    r.Method,
				Path:      r.URL.Path,
				TimeStart: time.Now(),
			}
		}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			// если выше уже положили — уважаем, не перезаписываем
			if _, ok := CurrentLogCtx(ctx); ok {
				next.ServeHTTP(w, r)
				return
			}

			lc := factory(r)
			ctx = WithLogCtx(ctx, lc)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
