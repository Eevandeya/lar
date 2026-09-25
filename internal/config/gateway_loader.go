package config

import (
	"errors"
	"net"
	"os"

	"gopkg.in/yaml.v3"
)

var ErrNoMachines = errors.New("no machines in config")

var defaultServerPort = uint16(8080)
var defaultServerHost = net.ParseIP("0.0.0.0")
var defaultServerBroadcast = net.ParseIP("192.168.1.255")
var defaultSSHPort = uint16(22)

func decodeGateway(data []byte) (*GatewayConfigRaw, error) {
	var cfg GatewayConfigRaw

	err := yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, &ParseError{err}
	}

	return &cfg, nil
}

func validateTLSConfig(tls *TLSConfigRaw) error {
	if tls == nil {
		return nil
	}

	tlsFieldErr := NestedFieldError{
		Field: "tls",
		Type:  Incomplete,
	}

	if tls.KeyFilePath == nil {
		tlsFieldErr.Errors = append(tlsFieldErr.Errors, FieldError{Field: "key-file"})
	}

	if tls.CertificateFilePath == nil {
		tlsFieldErr.Errors = append(tlsFieldErr.Errors, FieldError{Field: "cert-file"})
	}

	if len(tlsFieldErr.Errors) > 0 {
		return tlsFieldErr
	}

	return nil
}

func validateSSHConfig(ssh *SSHConfigRaw) error {
	if ssh == nil {
		return nil
	}

	sshFieldErr := NestedFieldError{
		Field: "ssh",
		Type:  Incomplete,
	}

	if ssh.User == nil {
		sshFieldErr.Errors = append(sshFieldErr.Errors, FieldError{Field: "user"})
	}

	if ssh.IdentityFilePath == nil {
		sshFieldErr.Errors = append(sshFieldErr.Errors, FieldError{Field: "identity-file"})
	}

	if ssh.OS == nil {
		sshFieldErr.Errors = append(sshFieldErr.Errors, FieldError{Field: "os"})
	} else if _, err := parseOS(*ssh.OS); err != nil {
		sshFieldErr.Errors = append(sshFieldErr.Errors, FieldError{Field: "os", Type: Invalid})
	}

	if len(sshFieldErr.Errors) > 0 {
		return sshFieldErr
	}

	return nil
}

func validateGateway(raw *GatewayConfigRaw) error {
	if raw == nil {
		return ErrNilConfig
	}

	var configErr ConfigError

	if raw.Server == nil {
		configErr.AddFieldErr("server")
	} else {
		serverFieldErr := NestedFieldError{Field: "server", Type: Container}

		if raw.Server.Secret == nil {
			serverFieldErr.AddFieldErr("secret")
		}

		err := validateTLSConfig(raw.Server.TLSConfig)
		if err != nil {
			serverFieldErr.Add(err)
		}

		configErr.AddIfNotEmpty(serverFieldErr)
	}

	if len(raw.Machines) == 0 {
		configErr.AddFieldErr("machines")
	}

	machinesFieldErr := NestedFieldError{Field: "machines", Type: Container}

	for key, value := range raw.Machines {
		machineFieldErr := NestedFieldError{Field: key, Type: Container}

		if value == nil {
			machineFieldErr.AddFieldErr(key)
		} else {
			if value.Address == nil {
				machineFieldErr.AddFieldErr("address")
			}

			err := validateSSHConfig(value.SSHConfig)
			if err != nil {
				machineFieldErr.Add(err)
			}
		}

		machinesFieldErr.AddIfNotEmpty(machineFieldErr)
	}

	configErr.AddIfNotEmpty(machinesFieldErr)

	if !configErr.IsEmpty() {
		return configErr
	}

	return nil
}

func buildTLSConfig(raw *TLSConfigRaw) *TLSConfig {
	if raw == nil {
		return nil
	}

	return &TLSConfig{
		CertificateFilePath: *raw.CertificateFilePath,
		KeyFilePath:         *raw.KeyFilePath,
	}
}

func buildSSHConfig(raw *SSHConfigRaw) *SSHConfig {
	if raw == nil {
		return nil
	}

	var sshPort uint16

	if raw.Port == nil {
		sshPort = defaultSSHPort
	} else {
		sshPort = *raw.Port
	}

	os, _ := parseOS(*raw.OS)

	return &SSHConfig{
		User:             *raw.User,
		Port:             sshPort,
		IdentityFilePath: *raw.IdentityFilePath,
		OS:               os,
	}
}

// Call ONLY after validateGateway(raw)
func buildGateway(raw *GatewayConfigRaw) (*GatewayConfig, error) {
	cfg := GatewayConfig{
		Machines: make(map[string]*Machine),
	}

	cfg.Server.Secret = *raw.Server.Secret
	cfg.Server.ARPInterfaceName = raw.Server.ARPInterfaceName

	if raw.Server.Port == nil {
		cfg.Server.Port = defaultServerPort
	} else {
		cfg.Server.Port = *raw.Server.Port
	}

	if raw.Server.Host == nil {
		cfg.Server.Host = defaultServerHost
	} else {
		cfg.Server.Host = net.IP(raw.Server.Host)
	}

	if raw.Server.Broadcast == nil {
		cfg.Server.Broadcast = defaultServerBroadcast
	} else {
		cfg.Server.Broadcast = net.IP(raw.Server.Broadcast)
	}

	cfg.Server.TLSConfig = buildTLSConfig(raw.Server.TLSConfig)

	for key, value := range raw.Machines {
		cfg.Machines[key] = &Machine{
			Name:    key,
			Address: net.IP(value.Address),
		}

		machine := cfg.Machines[key]

		machine.MAC = net.HardwareAddr(value.MAC)

		machine.SSHConfig = buildSSHConfig(value.SSHConfig)

		if machine.MAC != nil {
			machine.Capabilities.Wake = true
		}

		if machine.MAC != nil && cfg.Server.ARPInterfaceName != nil {
			machine.Capabilities.Status = true
		}

		if machine.SSHConfig != nil {
			machine.Capabilities.Shutdown = true
		}
	}

	var machinesWithNoCapabilities []string

	for key, value := range cfg.Machines {
		if !value.Capabilities.Shutdown && !value.Capabilities.Wake && !value.Capabilities.Status {
			machinesWithNoCapabilities = append(machinesWithNoCapabilities, key)
		}
	}

	if len(machinesWithNoCapabilities) > 0 {
		return nil, NoCapabilitiesErr{Machines: machinesWithNoCapabilities}
	}

	return &cfg, nil
}

func LoadGateway(path string) (*GatewayConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &Error{err}
	}

	raw, err := decodeGateway(data)
	if err != nil {
		return nil, &Error{err}
	}

	err = validateGateway(raw)
	if err != nil {
		return nil, &Error{err}
	}

	cfg, err := buildGateway(raw)
	if err != nil {
		return nil, &Error{err}
	}

	return cfg, nil
}
