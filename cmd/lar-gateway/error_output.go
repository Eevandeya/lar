package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/eevandeya/lar/internal/colors"
	"github.com/eevandeya/lar/internal/config"
	"go.yaml.in/yaml/v3"
)

func handleError(err error) {
	errorPrefix := fmt.Sprintf("%sError:%s", colors.Red, colors.Reset)

	var typeErr *yaml.TypeError

	var configErr *config.ConfigError

	switch {
	case errors.As(err, &typeErr):
		_, _ = fmt.Fprintf(os.Stderr, "%s invalid config: %s\n", errorPrefix, typeErr.Error())

	case errors.As(err, &configErr):
		_, _ = fmt.Fprintf(os.Stderr, "%s  %s\n", errorPrefix, config.FormatConfigError(configErr))

	default:
		_, _ = fmt.Fprintf(os.Stderr, "%s invalid config: %s\n", errorPrefix, err.Error())

	}
}
