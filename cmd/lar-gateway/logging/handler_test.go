package logging

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/eevandeya/lar/internal/colors"
	"github.com/stretchr/testify/require"
)

func TestNew(t *testing.T) {
	var testWriter bytes.Buffer
	t.Run("default options", func(t *testing.T) {
		var opts *Options
		wantOpts := Options{Level: slog.LevelInfo}

		got := New(&testWriter, opts)

		require.Equal(t, wantOpts, got.opts)
	})

	t.Run("empty options", func(t *testing.T) {
		opts := Options{}
		wantOpts := Options{Level: slog.LevelInfo}

		got := New(&testWriter, &opts)

		require.Equal(t, wantOpts, got.opts)
	})

	t.Run("custom options", func(t *testing.T) {
		opts := Options{Level: slog.LevelDebug}

		got := New(&testWriter, &opts)

		require.Equal(t, opts, got.opts)
	})
}

func TestGetLevelANSIColor(t *testing.T) {
	tests := []struct {
		name  string
		level slog.Level
		want  string
	}{
		{
			name:  "info",
			level: slog.LevelInfo,
			want:  colors.Green,
		},
		{
			name:  "warn",
			level: slog.LevelWarn,
			want:  colors.Yellow,
		},
		{
			name:  "error",
			level: slog.LevelError,
			want:  colors.Red,
		},
		{
			name:  "debug",
			level: slog.LevelDebug,
			want:  colors.Cyan,
		},
		{
			name:  "unknown",
			level: slog.Level(100),
			want:  "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := getLevelANSIColor(tt.level)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestFormatLevel(t *testing.T) {
	tests := []struct {
		name  string
		level slog.Level
		want  string
	}{
		{
			name:  "info",
			level: slog.LevelInfo,
			want:  "INFO ",
		},
		{
			name:  "warn",
			level: slog.LevelWarn,
			want:  "WARN ",
		},
		{
			name:  "debug",
			level: slog.LevelDebug,
			want:  "DEBUG",
		},
		{
			name:  "error",
			level: slog.LevelError,
			want:  "ERROR",
		},
		{
			name:  "unknown level",
			level: slog.Level(100),
			want:  "ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, formatLevel(tt.level))
		})
	}
}

type errorWriter struct{}

func (errorWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}
func TestLarHandlerHandle(t *testing.T) {
	// green: \033[32m
	// yellow: \033[33m
	// reset: \033[0m

	t.Run("no attrs", func(t *testing.T) {
		var buf bytes.Buffer
		h := New(&buf, nil)

		r := slog.NewRecord(
			time.Date(2026, 12, 24, 15, 30, 0, 0, time.UTC),
			slog.LevelInfo,
			"server started",
			0,
		)

		err := h.Handle(context.Background(), r)
		require.NoError(t, err)

		want := "\033[32mINFO \033[0m[Dec 24 15:30:00] server started\n"
		require.Equal(t, want, buf.String())
	})

	t.Run("attrs", func(t *testing.T) {
		var buf bytes.Buffer
		h := New(&buf, nil)

		r := slog.NewRecord(
			time.Date(2026, 12, 24, 15, 30, 0, 0, time.UTC),
			slog.LevelWarn,
			"server started",
			0,
		)
		r.AddAttrs(
			slog.String("host", "localhost"),
			slog.Int("port", 8080),
		)

		err := h.Handle(context.Background(), r)
		require.NoError(t, err)

		want := "\033[33mWARN \033[0m[Dec 24 15:30:00] server started \033[33mhost\033[0m=localhost \033[33mport\033[0m=8080\n"
		require.Equal(t, want, buf.String())
	})

	t.Run("writer error", func(t *testing.T) {
		h := New(errorWriter{}, nil)
		var r slog.Record

		err := h.Handle(context.Background(), r)

		require.EqualError(t, err, "write failed")
	})
}
