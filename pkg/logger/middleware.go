package logger

import (
	"net/http"
)

type Factory func(r *http.Request) (LogCtx, error)
