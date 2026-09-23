package config

import (
	"errors"
	"os"

	"gopkg.in/yaml.v3"
)

var ErrGatewayNotConfigured = errors.New("no gateway in client config")

func decodeClient(data []byte) (*ClientConfigRaw, error) {
	var cfg ClientConfigRaw

	err := yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, &ParseError{err}
	}

	return &cfg, nil
}

func validateClient(raw *ClientConfigRaw) error {
	if raw == nil {
		return ErrNilConfig
	}

	var configErr ConfigError

	if raw.Gateway == nil {
		configErr.AddFieldErr("gateway")
		return configErr
	}

	var gatewayFieldErr NestedFieldError

	if raw.Gateway.Address == nil {
		gatewayFieldErr.AddFieldErr("address")
	}

	if raw.Gateway.Secret == nil {
		gatewayFieldErr.AddFieldErr("secret")
	}

	configErr.AddIfNotEmpty(gatewayFieldErr)

	if !configErr.IsEmpty() {
		return configErr
	}

	return nil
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
