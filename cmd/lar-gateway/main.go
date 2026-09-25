package main

import (
	"fmt"
	"log/slog"
	"os"

	"github.com/eevandeya/lar/cmd/lar-gateway/logging"
	"github.com/eevandeya/lar/internal/config"
	"github.com/eevandeya/lar/internal/server"
	"github.com/eevandeya/lar/internal/version"
)

func main() {
	opts := parseFlags()

	logging.ConfigureLogging(opts.Debug)

	if opts.ShowVersion {
		fmt.Printf("lar-gateway version %s\n", version.Version)
		return
	}

	slog.Info("loading gateway config", "path", opts.ConfigPath)
	cfg, err := config.LoadGateway(opts.ConfigPath)
	if err != nil {
		handleError(err)
		os.Exit(1)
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

	slog.Info("starting server", "port", cfg.Server.Port, "host", cfg.Server.Host)
	if err = s.ListenAndServe(opts.UseHTTP); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
