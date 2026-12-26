package logging

import (
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConfigureLogging(t *testing.T) {
	originalLogger := slog.Default()
	t.Cleanup(func() {
		slog.SetDefault(originalLogger)
	})

	t.Run("debug is false", func(t *testing.T) {
		ConfigureLogging(false)

		logger := slog.Default()

		require.True(t, logger.Enabled(context.Background(), slog.LevelInfo))
		require.False(t, logger.Enabled(context.Background(), slog.LevelDebug))
	})

	t.Run("debug is true", func(t *testing.T) {
		ConfigureLogging(true)

		logger := slog.Default()

		require.True(t, logger.Enabled(context.Background(), slog.LevelInfo))
		require.True(t, logger.Enabled(context.Background(), slog.LevelDebug))
	})
}
