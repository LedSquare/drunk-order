package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

const (
	// Порог, который показывает, куда будет уходить лог
	ErrorFromLevel slog.Level = slog.LevelError
)

// main - Уровень логгирования ниже порога
// err - Уровень логгирования который равен или выше указанного
type dualHandler struct {
	main slog.Handler
	err  slog.Handler
}

func NewDualHandler(cfg config) (*dualHandler, []io.Closer, error) {
	mh, mc, err := newHandlerByChannel(cfg.Channel, cfg)
	if err != nil {
		return nil, nil, err
	}
	eh, ec, err := newHandlerByChannel(cfg.ErrorChannel, cfg)
	if err != nil {
		return nil, nil, err
	}

	cs := make([]io.Closer, 0, 2)
	cs = append(cs, mc)
	cs = append(cs, ec)

	return &dualHandler{
			main: mh,
			err:  eh,
		},
		cs,
		nil
}

// ----------
// Реализация методов хендлера slog
// ----------
func (h *dualHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.main.Enabled(ctx, level) || h.err.Enabled(ctx, level)
}

func (h *dualHandler) Handle(ctx context.Context, r slog.Record) error {
	// Подмешиваем атрибуты из LogCtx (request_id, method, path, ...)
	if lc, ok := CurrentLogCtx(ctx); ok {
		r.AddAttrs(lc.GetAttrs()...)
	}

	// slog.Record передаётся по значению, но AddAttrs мутирует слайс внутри.
	// Clone() создаёт копию с запасом capacity, чтобы безопасно передать в оба хендлера.
	if r.Level >= ErrorFromLevel {
		return h.err.Handle(ctx, r.Clone())
	}
	return h.main.Handle(ctx, r.Clone())
}

func (h *dualHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &dualHandler{
		main: h.main.WithAttrs(attrs),
		err:  h.err.WithAttrs(attrs),
	}
}

func (h *dualHandler) WithGroup(name string) slog.Handler {
	return &dualHandler{
		main: h.main.WithGroup(name),
		err:  h.err.WithGroup(name),
	}
}

// ----------
// Внутренние методы
// ----------
func newHandlerByChannel(out OutputType, cfg config) (slog.Handler, io.Closer, error) {
	opts := slog.HandlerOptions{
		AddSource: cfg.AddSource,
		Level:     cfg.Level,
	}
	w, err := resolverWriter(out)
	if err != nil {
		return nil, nil, err
	}

	h, err := resolveSlogHandler(cfg.Format, w, opts)
	if err != nil {
		return nil, nil, err
	}

	// Отдаём только при использовании output=file,
	// иначе невозможно ничего записать в stdout после shutdown
	if out == OutputFile {
		if c, ok := w.(io.Closer); ok {
			return h, c, nil
		}
	}

	return h, nil, nil
}

func resolverWriter(out OutputType) (io.Writer, error) {
	switch out {
	case OutputStdout:
		return os.Stdout, nil
	case OutputStderr:
		return os.Stderr, nil
	case OutputFile:
		return openFile()
	case OutputDiscard:
		return io.Discard, nil
	default:
		panic(fmt.Sprintf("logger: unknown output type %q", out))
	}
}

func openFile() (io.Writer, error) {
	if err := os.MkdirAll(FileOutputPath, 0o755); err != nil {
		return nil, fmt.Errorf("logger: mkdir %q: %w", FileOutputPath, err)
	}

	filename := time.Now().Format("2006_01_02") + ".log"
	path := filepath.Join(FileOutputPath, filename)

	f, err := os.OpenFile(
		path,
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0o644,
	)

	if err != nil {
		return nil, fmt.Errorf("logger: open %q: %w", path, err)
	}

	return f, nil
}

func resolveSlogHandler(format Format, w io.Writer, opts slog.HandlerOptions) (slog.Handler, error) {
	if format == FormatText {
		return slog.NewTextHandler(w, &opts), nil
	}

	return slog.NewJSONHandler(w, &opts), nil
}
