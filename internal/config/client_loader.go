package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

func decodeClient(data []byte) (*ClientConfigRaw, error) {
	var cfg ClientConfigRaw

	err := yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, &ParseError{err}
	}

	return &cfg, nil
}

// Call only after validateClient(raw)
func buildClient(raw *ClientConfigRaw) *ClientConfig {
	return &ClientConfig{
		Gateway: Gateway{
			Address: *raw.Gateway.Address,
			Secret:  *raw.Gateway.Secret,
		},
	}
}

func LoadClient(path string) (*ClientConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &Error{err}
	}

	raw, err := decodeClient(data)
	if err != nil {
		return nil, &Error{err}
	}

	err = validateClient(raw)
	if err != nil {
		return nil, &Error{err}
	}

	return buildClient(raw), nil
}
