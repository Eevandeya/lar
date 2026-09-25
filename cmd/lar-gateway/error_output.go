package main

import (
	"errors"
	"fmt"
	"net"
	"os"

	"github.com/eevandeya/lar/internal/colors"
	"github.com/eevandeya/lar/internal/config"
	"go.yaml.in/yaml/v3"
)

func handleError(err error) {
	errorPrefix := fmt.Sprintf("%sError:%s", colors.Red, colors.Reset)

	var addrErr *net.AddrError
	var typeErr *yaml.TypeError

	var configErr config.ConfigError

	switch {
	case errors.As(err, &addrErr):
		_, _ = fmt.Fprintf(os.Stderr, "%s invalid config: invalid mac address: %s\n",
			errorPrefix, addrErr.Addr)

	case errors.As(err, &typeErr):
		_, _ = fmt.Fprintf(os.Stderr, "%s invalid config: %s\n", errorPrefix, typeErr.Error())

	case errors.As(err, &configErr):
		_, _ = fmt.Fprintf(os.Stderr, "%s  %s\n", errorPrefix, config.FormatConfigError(configErr))

	case errors.Is(err, config.ErrUnsupportedIPVersion) || errors.Is(err, config.ErrInvalidIPAddress):
		// TODO: too little error message context here
		_, _ = fmt.Fprintf(os.Stderr, "%s invalid config: %s\n", errorPrefix, err.Error())

	default:
		_, _ = fmt.Fprintf(os.Stderr, "%s invalid config: %s\n", errorPrefix, err.Error())

	}
}
