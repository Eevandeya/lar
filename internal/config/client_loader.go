package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

func validateClientConfig(cfg ClientConfig) error {
	if cfg.Gateway == nil {
		return ErrGatewayNotConfigured
	}
	return nil
}

func LoadClient(path string) (*ClientConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &Error{err}
	}

	cfg := ClientConfig{}

	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, &Error{&ParseError{err}}
	}

	err = validateClientConfig(cfg)
	if err != nil {
		return nil, &Error{err}
	}

	return &cfg, nil
}
