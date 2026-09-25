package logging

import (
	"log/slog"
	"os"
)

func ConfigureLogging(debug bool) {
	var logLevel slog.Level
	if debug {
		logLevel = slog.LevelDebug
	} else {
		logLevel = slog.LevelInfo
	}
	logger := slog.New(New(os.Stdout, &Options{
		Level: logLevel,
	}))
	slog.SetDefault(logger)
}
