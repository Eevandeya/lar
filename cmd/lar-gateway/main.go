package main

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"

	"github.com/eevandeya/lar/internal/config"
	"github.com/eevandeya/lar/internal/server"
	"github.com/eevandeya/lar/internal/version"
	"gopkg.in/yaml.v3"
)

const (
	red   = "\033[31m"
	reset = "\033[0m"
)

func main() {
	opts := parseFlags()

	var logLevel slog.Level
	if opts.Debug {
		logLevel = slog.LevelDebug
	} else {
		logLevel = slog.LevelInfo
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))
	slog.SetDefault(logger)

	if opts.ShowVersion {
		fmt.Printf("lar-gateway version %s\n", version.Version)
		return
	}

	var err error
	slog.Info("loading gateway config", "path", opts.ConfigPath)
	cfg, err := config.LoadGateway(opts.ConfigPath)
	if err != nil {
		errorPrefix := fmt.Sprintf("%sError:%s", red, reset)

		var addrErr *net.AddrError
		var typeErr *yaml.TypeError

		var configErr *config.ConfigError

		switch {
		case errors.As(err, &addrErr):
			_, _ = fmt.Fprintf(os.Stderr, "%s invalid config: invalid mac address: %s\n",
				errorPrefix, addrErr.Addr)

		case errors.As(err, &typeErr):
			_, _ = fmt.Fprintf(os.Stderr, "%s invalid config: %s\n", errorPrefix, typeErr.Error())

		case errors.As(err, &configErr):

		case errors.Is(err, config.ErrUnsupportedIPVersion) || errors.Is(err, config.ErrInvalidIPAddress):
			// TODO: too little error message context here
			_, _ = fmt.Fprintf(os.Stderr, "%s invalid config: %s\n", errorPrefix, err.Error())

		default:
			_, _ = fmt.Fprintf(os.Stderr, "%s invalid config: %s\n", errorPrefix, err.Error())

		}
		return
	}

	if !opts.UseHTTP && cfg.Server.TLSConfig == nil {
		fmt.Print(
			"TLS configuration is not set and --insecure is not enabled.\n\n" +
				"The server requires TLS configuration to run securely over HTTPS.\n" +
				"If you intentionally want to use unencrypted HTTP, start the server with\n--insecure.\n\n" +
				"WARNING: HTTP traffic is unencrypted and may expose sensitive data.\n" +
				"Use --insecure only if you understand and accept the security risks.\n")
		return
	}

	s := server.NewServerWithDependencies(cfg)

	slog.Info("starting server", "port", cfg.Server.Port)
	if err = s.ListenAndServe(opts.UseHTTP); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
