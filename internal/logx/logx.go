package logx

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"

	"wallpaper/internal/config"
)

type metaKey struct{}

// Meta 挂在请求 context 上，中间件共享同一指针，便于外层在调用结束后读到内层写入的调用方。
type Meta struct {
	RequestID string
	Caller    string
}

func New(cfg config.LogConfig) *slog.Logger {
	return NewWriter(os.Stderr, cfg)
}

func NewWriter(w io.Writer, cfg config.LogConfig) *slog.Logger {
	level := slog.LevelInfo
	switch strings.ToLower(cfg.Level) {
	case "debug":
		level = slog.LevelDebug
	case "warn":
		level = slog.LevelWarn
	case "error":
		level = slog.LevelError
	}
	opts := &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 && a.Key == slog.TimeKey {
				a.Key = "timestamp"
			}
			return a
		},
	}
	var handler slog.Handler
	if strings.ToLower(cfg.Format) == "text" {
		handler = slog.NewTextHandler(w, opts)
	} else {
		handler = slog.NewJSONHandler(w, opts)
	}
	return slog.New(handler)
}

func WithMeta(ctx context.Context, meta *Meta) context.Context {
	return context.WithValue(ctx, metaKey{}, meta)
}

func MetaFrom(ctx context.Context) *Meta {
	meta, _ := ctx.Value(metaKey{}).(*Meta)
	return meta
}

func WithModule(ctx context.Context, logger *slog.Logger, module string) *slog.Logger {
	attrs := []any{"module", module}
	if meta := MetaFrom(ctx); meta != nil {
		if meta.RequestID != "" {
			attrs = append(attrs, "requestId", meta.RequestID)
		}
		if meta.Caller != "" {
			attrs = append(attrs, "caller", meta.Caller)
		}
	}
	return logger.With(attrs...)
}
