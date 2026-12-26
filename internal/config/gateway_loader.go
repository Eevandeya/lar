package config

import (
	"net"
	"os"

	"gopkg.in/yaml.v3"
)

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

func buildTLSConfig(raw *TLSConfigRaw) *TLSConfig {
	if raw == nil {
		return nil
	}

	// CertificateFilePath and KeyFilePath are guaranteed to be non-nil by validation.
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
		sshPort = uint16(*raw.Port)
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
		cfg.Server.Port = uint16(*raw.Server.Port)
	}

	if raw.Server.Host == nil {
		cfg.Server.Host = defaultServerHost
	} else {
		cfg.Server.Host = net.ParseIP(*raw.Server.Host)
	}

	if raw.Server.Broadcast == nil {
		cfg.Server.Broadcast = defaultServerBroadcast
	} else {
		cfg.Server.Broadcast = net.ParseIP(*raw.Server.Broadcast)
	}

	cfg.Server.TLSConfig = buildTLSConfig(raw.Server.TLSConfig)

	for machineName, value := range raw.Machines {
		cfg.Machines[machineName] = &Machine{
			Name:    machineName,
			Address: net.ParseIP(*value.Address),
		}

		machine := cfg.Machines[machineName]

		if value.MAC != nil {
			machine.MAC, _ = net.ParseMAC(*value.MAC)
		}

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
