package logger

import (
	"log/slog"
	"time"
)

type ctxKey struct{}

const BaseFieldsCount = 5

// Возвращает атрибуты для добавления в каждую запись лога
// Может вернуть nil / пустой слайс - означает, что не нужно добавлять атрибуты
// Внутри реализации обязательно нужно смешать свои атрибуты с базовыми
type LogCtx interface {
	GetAttrs() []slog.Attr
}

type BaseCtx struct {
	RequestID string
	Method    string
	Path      string
	TraceID   string
	TimeStart time.Time
}

func (c BaseCtx) GetAttrs() []slog.Attr {
	attrs := make([]slog.Attr, 0, BaseFieldsCount)
	if c.RequestID != "" {
		attrs = append(attrs, slog.String("request_id", c.RequestID))
	}

	if c.Method != "" {
		attrs = append(attrs, slog.String("method", c.Method))
	}

	if c.Path != "" {
		attrs = append(attrs, slog.String("path", c.Path))
	}

	if c.TraceID != "" {
		attrs = append(attrs, slog.String("trace_id", c.TraceID))
	}

	if !c.TimeStart.IsZero() {
		attrs = append(attrs, slog.Time("time_start", c.TimeStart))
	}

	return attrs
}

func (c BaseCtx) ElapsedAttr() slog.Attr {
	if c.TimeStart.IsZero() {
		return slog.Attr{}
	}
	return slog.Int64("elapsed_ms", time.Since(c.TimeStart).Milliseconds())
}
