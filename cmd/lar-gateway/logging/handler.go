package logging

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"sync"

	"github.com/eevandeya/lar/internal/colors"
)

const timeLayout = "Jan 02 15:04:05"

type LarHandler struct {
	attrs []slog.Attr
	opts  Options
	mu    *sync.Mutex
	out   io.Writer
}

type Options struct {
	Level slog.Leveler
}

func New(w io.Writer, opts *Options) *LarHandler {
	h := &LarHandler{out: w, mu: &sync.Mutex{}}
	if opts != nil {
		h.opts = *opts
	}
	if h.opts.Level == nil {
		h.opts.Level = slog.LevelInfo
	}
	return h
}

func (h *LarHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.opts.Level.Level()
}

func getLevelANSIColor(level slog.Level) string {
	switch level {
	case slog.LevelInfo:
		return colors.Green
	case slog.LevelWarn:
		return colors.Yellow
	case slog.LevelError:
		return colors.Red
	case slog.LevelDebug:
		return colors.Cyan
	default:
		return ""
	}
}

func formatLevel(level slog.Level) string {
	switch level {
	case slog.LevelInfo:
		return "INFO "
	case slog.LevelWarn:
		return "WARN "
	case slog.LevelDebug:
		return "DEBUG"
	default:
		return "ERROR"
	}
}

func (h *LarHandler) Handle(_ context.Context, r slog.Record) error {
	buf := bytes.Buffer{}
	color := getLevelANSIColor(r.Level)

	fmt.Fprintf(&buf, "%s%s%s[%s] %s",
		color,
		formatLevel(r.Level),
		colors.Reset,
		r.Time.Format(timeLayout),
		r.Message)

	r.Attrs(func(a slog.Attr) bool {
		fmt.Fprintf(&buf, " %s%s%s=%v",
			color,
			a.Key,
			colors.Reset,
			a.Value.Any())
		return true
	})

	buf.WriteString("\n")

	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := h.out.Write(buf.Bytes())
	return err
}

// WithAttrs is not supported.
func (h *LarHandler) WithAttrs(_ []slog.Attr) slog.Handler {
	return h
}

// WithGroup is not supported.
func (h *LarHandler) WithGroup(_ string) slog.Handler {
	return h
}
