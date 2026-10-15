package logger

import (
	"net/http"
)

// Функция создания контекста
type Factory func(r *http.Request) (LogCtx, error)
