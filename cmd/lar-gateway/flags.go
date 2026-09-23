package main

import "flag"

type options struct {
	ShowVersion bool
	UseHTTP     bool
	Debug       bool
	ConfigPath  string
}

func parseFlags() options {
	var opts options

	flag.BoolVar(&opts.ShowVersion, "version", false, "version for lar-gateway")
	flag.BoolVar(&opts.UseHTTP, "insecure", false, "allow the server to run without TLS using unencrypted HTTP.")
	flag.BoolVar(&opts.Debug, "debug", false, "enable debug output")
	flag.StringVar(&opts.ConfigPath, "config", "/etc/lar-gateway/config.yml", "path to config file")

	flag.Parse()

	return opts
}
