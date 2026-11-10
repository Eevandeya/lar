package config

import (
	"errors"
	"math"
	"net"
)

var ErrNilConfig = errors.New("config is nil")
var ErrGatewayNotConfigured = errors.New("no gateway in client config")
var ErrNoMachines = errors.New("no machines in config")

const minSecretLength = 32

func isValidIPv4(value string) bool {
	ip := net.ParseIP(value)
	if ip == nil {
		return false
	}
	if ip.To4() == nil {
		return false
	}
	return true
}

func isValidMAC(value string) bool {
	addr, err := net.ParseMAC(value)
	if err != nil {
		return false
	}
	if len(addr) != 6 {
		return false
	}
	return true
}

func isValidPort(value int) bool {
	return 0 < value && value <= math.MaxUint16
}

// addEmptyStringError checks if value is empty
// if value is nil return false
// if value is not nil and empty return false and add error to dst (invalid)
// if value is not empty return true (valid)
func addEmptyStringError(field string, value *string, dst *FieldError) bool {
	if dst == nil {
		return true
	}

	if value == nil {
		return false
	}

	if *value == "" {
		dst.Add(field, ErrEmptyValue)
		return false
	}
	return true
}

func addInvalidPortError(field string, value *int, dst *FieldError) {
	if dst == nil {
		return
	}
	if value != nil && !isValidPort(*value) {
		dst.Add(field, ErrInvalidValue)
	}
}

func addInvalidIPv4Error(field string, value string, dst *FieldError) {
	if dst == nil {
		return
	}
	if !isValidIPv4(value) {
		dst.Add(field, ErrInvalidFormat)
	}
}

func addInvalidMACError(field string, value string, dst *FieldError) {
	if dst == nil {
		return
	}
	if !isValidMAC(value) {
		dst.Add(field, ErrInvalidFormat)
	}
}

func validateClientStructure(raw ClientConfigRaw) *ConfigError {
	var configErr ConfigError

	if raw.Gateway == nil {
		configErr.Add("gateway", ErrMissing)
		return &configErr
	}

	gatewayFieldErr := FieldError{
		Field: "gateway",
		Err:   ErrInvalidSection,
	}

	if raw.Gateway.Address == nil {
		gatewayFieldErr.Add("address", ErrMissing)
	}

	if raw.Gateway.Secret == nil {
		gatewayFieldErr.Add("secret", ErrMissing)
	}

	configErr.AddIfNotEmpty(gatewayFieldErr)

	if !configErr.IsEmpty() {
		return &configErr
	}

	return nil
}

// *ClientConfigRaw is not nil
func validateClientSemantics(raw ClientConfigRaw) *ConfigError {
	var configErr ConfigError

	if raw.Gateway == nil {
		return nil
	}

	gatewayFieldErr := FieldError{
		Field: "gateway",
		Err:   ErrInvalidSection,
	}

	if raw.Gateway.Address != nil && *raw.Gateway.Address == "" {
		gatewayFieldErr.Add("address", ErrEmptyValue)
	}

	if raw.Gateway.Secret != nil && *raw.Gateway.Secret == "" {
		gatewayFieldErr.Add("secret", ErrEmptyValue)
	}

	configErr.AddIfNotEmpty(gatewayFieldErr)

	if !configErr.IsEmpty() {
		return &configErr
	}

	return nil
}

func validateClient(raw *ClientConfigRaw) error {
	if raw == nil {
		return ErrNilConfig
	}

	validationErr := validateClientStructure(*raw)
	semanticValidationErr := validateClientSemantics(*raw)

	// can not merge into nil
	// validationErr must be initialized
	if validationErr == nil {
		validationErr = &ConfigError{}
	}

	validationErr.Merge(semanticValidationErr)

	if !validationErr.IsEmpty() {
		return validationErr
	}

	return nil
}

func validateTLSConfigStructure(tls *TLSConfigRaw) *FieldError {
	if tls == nil {
		return nil
	}

	tlsFieldErr := FieldError{
		Field: "tls",
		Err:   ErrIncompleteSection,
	}

	if tls.KeyFilePath == nil {
		tlsFieldErr.Add("key-file", ErrMissing)
	}

	if tls.CertificateFilePath == nil {
		tlsFieldErr.Add("cert-file", ErrMissing)
	}

	if len(tlsFieldErr.Errors) > 0 {
		return &tlsFieldErr
	}

	return nil
}

func validateSSHConfigStructure(ssh *SSHConfigRaw) *FieldError {
	if ssh == nil {
		return nil
	}

	sshFieldErr := FieldError{
		Field: "ssh",
		Err:   ErrIncompleteSection,
	}

	if ssh.User == nil {
		sshFieldErr.Add("user", ErrMissing)
	}

	if ssh.IdentityFilePath == nil {
		sshFieldErr.Add("identity-file", ErrMissing)
	}

	if ssh.OS == nil {
		sshFieldErr.Add("os", ErrMissing)
	}

	if len(sshFieldErr.Errors) > 0 {
		return &sshFieldErr
	}

	return nil
}

func validateGatewayStructure(raw GatewayConfigRaw) *ConfigError {
	var configErr ConfigError

	if raw.Server == nil {
		configErr.Add("server", ErrMissing)
	} else {
		serverFieldErr := FieldError{Field: "server", Err: ErrInvalidSection}

		if raw.Server.Secret == nil {
			serverFieldErr.Add("secret", ErrMissing)
		}

		err := validateTLSConfigStructure(raw.Server.TLSConfig)
		if err != nil {
			serverFieldErr.AddError(*err)
		}

		configErr.AddIfNotEmpty(serverFieldErr)
	}

	if len(raw.Machines) == 0 {
		configErr.Add("machines", ErrMissing)
	}

	machinesFieldErr := FieldError{Field: "machines", Err: ErrInvalidSection}

	for name, machine := range raw.Machines {
		machineFieldErr := FieldError{Field: name, Err: ErrInvalidSection}

		if machine == nil {
			machine = &MachineRaw{}
		}

		if machine.Address == nil {
			machineFieldErr.Add("address", ErrMissing)
		}

		err := validateSSHConfigStructure(machine.SSHConfig)
		if err != nil {
			machineFieldErr.AddError(*err)
		}

		machinesFieldErr.AddIfNotEmpty(machineFieldErr)
	}

	configErr.AddIfNotEmpty(machinesFieldErr)

	if !configErr.IsEmpty() {
		return &configErr
	}

	return nil
}

func validateGatewaySemantics(raw GatewayConfigRaw) *ConfigError {
	var configErr ConfigError

	if raw.Server != nil {
		serverFieldErr := FieldError{Field: "server", Err: ErrInvalidSection}

		if notEmpty := addEmptyStringError("secret", raw.Server.Secret, &serverFieldErr); notEmpty {
			if len(*raw.Server.Secret) < minSecretLength {
				serverFieldErr.Add("secret", ErrTooShort)
			}
		}

		if notEmpty := addEmptyStringError("host", raw.Server.Host, &serverFieldErr); notEmpty {
			addInvalidIPv4Error("host", *raw.Server.Host, &serverFieldErr)
		}

		if notEmpty := addEmptyStringError("broadcast", raw.Server.Broadcast, &serverFieldErr); notEmpty {
			addInvalidIPv4Error("broadcast", *raw.Server.Broadcast, &serverFieldErr)
		}

		addEmptyStringError("arp-interface", raw.Server.ARPInterfaceName, &serverFieldErr)
		addInvalidPortError("port", raw.Server.Port, &serverFieldErr)

		if raw.Server.TLSConfig != nil {
			tlsFieldErr := FieldError{Field: "tls", Err: ErrInvalidSection}
			addEmptyStringError("cert-file", raw.Server.TLSConfig.CertificateFilePath, &tlsFieldErr)
			addEmptyStringError("key-file", raw.Server.TLSConfig.KeyFilePath, &tlsFieldErr)
			serverFieldErr.AddIfNotEmpty(tlsFieldErr)
		}

		configErr.AddIfNotEmpty(serverFieldErr)
	}

	if raw.Machines != nil {
		machinesFieldErr := FieldError{Field: "machines", Err: ErrInvalidSection}

		for name, machine := range raw.Machines {
			if raw.Machines[name] != nil {
				machineFieldErr := FieldError{Field: name, Err: ErrInvalidSection}

				if notEmpty := addEmptyStringError("address", machine.Address, &machineFieldErr); notEmpty {
					addInvalidIPv4Error("address", *machine.Address, &machineFieldErr)
				}

				if notEmpty := addEmptyStringError("mac", machine.MAC, &machineFieldErr); notEmpty {
					addInvalidMACError("mac", *machine.MAC, &machineFieldErr)
				}

				if machine.SSHConfig != nil {
					sshFieldErr := FieldError{Field: "ssh", Err: ErrInvalidSection}

					addInvalidPortError("port", machine.SSHConfig.Port, &sshFieldErr)
					addEmptyStringError("user", machine.SSHConfig.User, &sshFieldErr)
					addEmptyStringError("identity-file", machine.SSHConfig.IdentityFilePath, &sshFieldErr)

					if notEmpty := addEmptyStringError("os", machine.SSHConfig.OS, &sshFieldErr); notEmpty {
						if _, err := parseOS(*machine.SSHConfig.OS); err != nil {
							sshFieldErr.Add("os", ErrInvalidValue)
						}
					}
					machineFieldErr.AddIfNotEmpty(sshFieldErr)
				}
				machinesFieldErr.AddIfNotEmpty(machineFieldErr)
			}
		}
		configErr.AddIfNotEmpty(machinesFieldErr)
	}

	if !configErr.IsEmpty() {
		return &configErr
	}

	return nil
}

func validateGateway(raw *GatewayConfigRaw) error {
	if raw == nil {
		return ErrNilConfig
	}

	validationErr := validateGatewayStructure(*raw)
	semanticsValidationErr := validateGatewaySemantics(*raw)

	// can not merge into nil
	// validationErr must be initialized
	if validationErr == nil {
		validationErr = &ConfigError{}
	}

	validationErr.Merge(semanticsValidationErr)

	if !validationErr.IsEmpty() {
		return validationErr
	}

	return nil
}
