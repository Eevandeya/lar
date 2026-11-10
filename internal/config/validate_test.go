package config

import (
	"errors"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func sortMachines(err *ConfigError) {
	if err != nil && len(err.Errors) > 0 {
		var idx *int
		for i, e := range err.Errors {
			if e.Field == "machines" {
				idx = new(i)
			}
		}

		if idx != nil {
			slices.SortFunc(err.Errors[*idx].Errors, func(a FieldError, b FieldError) int {
				if a.Field < b.Field {
					return -1
				} else if a.Field > b.Field {
					return 1
				} else {
					return 0
				}
			})
		}
	}
}

func TestIsValidIPv4(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantOutput bool
	}{
		{
			name:       "valid ipv4",
			input:      "192.168.1.43",
			wantOutput: true,
		},
		{
			name:       "ipv4 with port",
			input:      "192.168.1.33:8080",
			wantOutput: false,
		},
		{
			name:       "ipv6",
			input:      "2001:0db8:85a3:0000:0000:8a2e:0370:7334",
			wantOutput: false,
		},
		{
			name:       "empty string",
			input:      "",
			wantOutput: false,
		},
		{
			name:       "invalid string",
			input:      "invalid",
			wantOutput: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := isValidIPv4(tt.input)
			require.Equal(t, tt.wantOutput, output)
		})
	}
}

func TestIsValidMAC(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantOutput bool
	}{
		// Valid MAC-48 addresses
		{
			name:       "valid mac colon-separated",
			input:      "bb:56:24:6f:f6:5a",
			wantOutput: true,
		},
		{
			name:       "valid mac hyphen-separated",
			input:      "bb-56-24-6f-f6-5a",
			wantOutput: true,
		},
		{
			name:       "valid mac dot-separated",
			input:      "bb56.246f.f65a",
			wantOutput: true,
		},
		{
			name:       "valid mac without separators",
			input:      "bb56246ff65a",
			wantOutput: true,
		},
		{
			name:       "valid mac uppercase",
			input:      "BB:56:24:6F:F6:5A",
			wantOutput: true,
		},
		{
			name:       "valid mac mixed case",
			input:      "Bb:56:24:6f:F6:5a",
			wantOutput: true,
		},

		// Invalid addresses
		{
			name:       "empty string",
			input:      "",
			wantOutput: false,
		},
		{
			name:       "invalid string",
			input:      "invalid",
			wantOutput: false,
		},
		{
			name:       "invalid mac",
			input:      "bb:56:24:6f:f6:zz",
			wantOutput: false,
		},

		// Unsupported address lengths
		{
			name:       "EUI-64",
			input:      "02:00:5e:10:00:00:00:01",
			wantOutput: false,
		},
		{
			name:       "IP over InfiniBand",
			input:      "00:00:00:00:fe:80:00:00:00:00:00:00:02:00:5e:10:00:00:00:01",
			wantOutput: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := isValidMAC(tt.input)
			require.Equal(t, tt.wantOutput, output)
		})
	}
}

func TestIfValidPort(t *testing.T) {
	tests := []struct {
		name       string
		input      int
		wantOutput bool
	}{
		{
			name:       "valid",
			input:      8080,
			wantOutput: true,
		},
		{
			name:       "zero",
			input:      0,
			wantOutput: false,
		},
		{
			name:       "max",
			input:      65535,
			wantOutput: true,
		},
		{
			name:       "negative",
			input:      -80,
			wantOutput: false,
		},
		{
			name:       "too big",
			input:      323933,
			wantOutput: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := isValidPort(tt.input)
			require.Equal(t, tt.wantOutput, output)
		})
	}
}

func TestAddEmptyStringError(t *testing.T) {
	t.Run("valid value", func(t *testing.T) {
		dst := FieldError{
			Field: "server",
			Err:   ErrInvalidSection,
		}
		field := "arp-interface"
		value := "eth0"

		output := addEmptyStringError(field, &value, &dst)

		require.True(t, output)
		require.Nil(t, dst.Errors)
	})

	t.Run("nil destination", func(t *testing.T) {
		var dst *FieldError
		field := "arp-interface"
		value := "eth0"

		output := addEmptyStringError(field, &value, dst)

		require.True(t, output)
	})

	t.Run("nil value", func(t *testing.T) {
		dst := FieldError{
			Field: "server",
			Err:   ErrInvalidSection,
		}
		field := "arp-interface"
		var value *string

		output := addEmptyStringError(field, value, &dst)

		require.False(t, output)
		require.Nil(t, dst.Errors)
	})

	t.Run("empty value", func(t *testing.T) {
		wantDstErrors := []FieldError{
			{"arp-interface", ErrEmptyValue, nil},
		}
		dst := FieldError{
			Field: "server",
			Err:   ErrInvalidSection,
		}
		field := "arp-interface"
		value := ""

		output := addEmptyStringError(field, &value, &dst)

		require.False(t, output)
		require.Equal(t, wantDstErrors, dst.Errors)
	})
}

func TestAddInvalidPortError(t *testing.T) {
	t.Run("valid value", func(t *testing.T) {
		dst := FieldError{
			Field: "server",
			Err:   ErrInvalidSection,
		}
		field := "port"
		value := 8080
		addInvalidPortError(field, &value, &dst)
		require.Nil(t, dst.Errors)
	})

	t.Run("nil destination", func(t *testing.T) {
		var dst *FieldError
		field := "port"
		value := 8080
		addInvalidPortError(field, &value, dst)
	})

	t.Run("nil value", func(t *testing.T) {
		dst := FieldError{
			Field: "server",
			Err:   ErrInvalidSection,
		}
		field := "port"
		var value *int
		addInvalidPortError(field, value, &dst)
		require.Nil(t, dst.Errors)
	})

	t.Run("invalid value", func(t *testing.T) {
		wantDstErrors := []FieldError{
			{"port", ErrInvalidValue, nil},
		}
		dst := FieldError{
			Field: "server",
			Err:   ErrInvalidSection,
		}
		field := "port"
		value := 80192
		addInvalidPortError(field, &value, &dst)
		require.Equal(t, wantDstErrors, dst.Errors)
	})
}

func TestAddInvalidIPv4Error(t *testing.T) {
	t.Run("valid value", func(t *testing.T) {
		dst := FieldError{
			Field: "server",
			Err:   ErrInvalidSection,
		}
		field := "broadcast"
		value := "192.168.1.255"
		addInvalidIPv4Error(field, value, &dst)
		require.Nil(t, dst.Errors)
	})

	t.Run("nil destination", func(t *testing.T) {
		var dst *FieldError
		field := "broadcast"
		value := "192.168.1.255"
		addInvalidIPv4Error(field, value, dst)
	})

	t.Run("invalid value", func(t *testing.T) {
		wantDstErrors := []FieldError{
			{"broadcast", ErrInvalidFormat, nil},
		}
		dst := FieldError{
			Field: "server",
			Err:   ErrInvalidSection,
		}
		field := "broadcast"
		value := "192.168.1.255.255"
		addInvalidIPv4Error(field, value, &dst)
		require.Equal(t, wantDstErrors, dst.Errors)
	})

	t.Run("empty value", func(t *testing.T) {
		wantDstErrors := []FieldError{
			{"broadcast", ErrInvalidFormat, nil},
		}
		dst := FieldError{
			Field: "server",
			Err:   ErrInvalidSection,
		}
		field := "broadcast"
		value := ""
		addInvalidIPv4Error(field, value, &dst)
		require.Equal(t, wantDstErrors, dst.Errors)
	})
}

func TestAddInvalidMACError(t *testing.T) {
	t.Run("valid value", func(t *testing.T) {
		dst := FieldError{
			Field: "pc1",
			Err:   ErrInvalidSection,
		}
		field := "mac"
		value := "bb:56:24:6f:f6:5a"
		addInvalidMACError(field, value, &dst)
		require.Nil(t, dst.Errors)
	})

	t.Run("nil destination", func(t *testing.T) {
		var dst *FieldError
		field := "mac"
		value := "bb:56:24:6f:f6:5a"
		addInvalidMACError(field, value, dst)
	})

	t.Run("invalid value", func(t *testing.T) {
		wantDstErrors := []FieldError{
			{"mac", ErrInvalidFormat, nil},
		}
		dst := FieldError{
			Field: "pc1",
			Err:   ErrInvalidSection,
		}
		field := "mac"
		value := "bb:56:24:6f:f6"
		addInvalidMACError(field, value, &dst)
		require.Equal(t, wantDstErrors, dst.Errors)
	})

	t.Run("empty value", func(t *testing.T) {
		wantDstErrors := []FieldError{
			{"mac", ErrInvalidFormat, nil},
		}
		dst := FieldError{
			Field: "pc1",
			Err:   ErrInvalidSection,
		}
		field := "mac"
		value := ""
		addInvalidMACError(field, value, &dst)
		require.Equal(t, wantDstErrors, dst.Errors)
	})
}

func TestValidateClientStructure(t *testing.T) {
	tests := []struct {
		name      string
		config    *ClientConfigRaw
		wantError *ConfigError
	}{
		{
			name: "valid config",
			config: &ClientConfigRaw{
				Gateway: &GatewayRaw{
					Address: new("https://lar.example.com"),
					Secret:  new("secret"),
				},
			},
			wantError: nil,
		},
		{
			name: "gateway field missing",
			config: &ClientConfigRaw{
				Gateway: nil,
			},
			wantError: configErr(
				field("gateway", ErrMissing),
			),
		},
		{
			name: "multiple field missing",
			config: &ClientConfigRaw{
				Gateway: &GatewayRaw{},
			},
			wantError: configErr(
				field("gateway", ErrInvalidSection,
					field("address", ErrMissing),
					field("secret", ErrMissing),
				),
			),
		},
		{
			name: "one field missing",
			config: &ClientConfigRaw{
				Gateway: &GatewayRaw{
					Secret: new("secret"),
				},
			},
			wantError: configErr(
				field("gateway", ErrInvalidSection,
					field("address", ErrMissing),
				),
			),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateClientStructure(*tt.config)
			require.Equal(t, tt.wantError, err)
		})
	}
}

func TestValidateClientSemantics(t *testing.T) {
	tests := []struct {
		name      string
		config    *ClientConfigRaw
		wantError *ConfigError
	}{
		{
			name:      "nil gateway",
			config:    &ClientConfigRaw{},
			wantError: nil,
		},
		{
			name: "nil gateway fields",
			config: &ClientConfigRaw{
				Gateway: &GatewayRaw{},
			},
			wantError: nil,
		},
		{
			name: "empty address",
			config: &ClientConfigRaw{
				Gateway: &GatewayRaw{
					Address: new(""),
				},
			},
			wantError: configErr(
				field("gateway", ErrInvalidSection,
					field("address", ErrEmptyValue),
				),
			),
		},
		{
			name: "empty secret",
			config: &ClientConfigRaw{
				Gateway: &GatewayRaw{
					Secret: new(""),
				},
			},
			wantError: configErr(
				field("gateway", ErrInvalidSection,
					field("secret", ErrEmptyValue),
				),
			),
		},
		{
			name: "valid config",
			config: &ClientConfigRaw{
				Gateway: &GatewayRaw{
					Secret:  new("a3452d7e49cc6654f9b904749cc76089"),
					Address: new("https://lar.example.com"),
				},
			},
			wantError: nil,
		},
		{
			name: "several field errors",
			config: &ClientConfigRaw{
				Gateway: &GatewayRaw{
					Address: new(""),
					Secret:  new(""),
				},
			},
			wantError: configErr(
				field("gateway", ErrInvalidSection,
					field("address", ErrEmptyValue),
					field("secret", ErrEmptyValue),
				),
			),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateClientSemantics(*tt.config)
			require.Equal(t, tt.wantError, err)
		})
	}
}

func TestValidateClient(t *testing.T) {
	tests := []struct {
		name      string
		config    *ClientConfigRaw
		wantError error
	}{
		{
			name:      "nil config",
			config:    nil,
			wantError: ErrNilConfig,
		},
		{
			name: "only structural errors",
			config: &ClientConfigRaw{
				Gateway: &GatewayRaw{
					Address: new("https://lar.example.com"),
				},
			},
			wantError: configErr(
				field("gateway", ErrInvalidSection,
					field("secret", ErrMissing),
				),
			),
		},
		{
			name: "only semantic errors",
			config: &ClientConfigRaw{
				Gateway: &GatewayRaw{
					Address: new("https://lar.example.com"),
					Secret:  new(""),
				},
			},
			wantError: configErr(
				field("gateway", ErrInvalidSection,
					field("secret", ErrEmptyValue),
				),
			),
		},
		{
			name: "structural and semantic errors",
			config: &ClientConfigRaw{
				Gateway: &GatewayRaw{
					Secret: new(""),
				},
			},
			wantError: configErr(
				field("gateway", ErrInvalidSection,
					field("address", ErrMissing),
					field("secret", ErrEmptyValue),
				),
			),
		},
		{
			name: "valid config",
			config: &ClientConfigRaw{
				Gateway: &GatewayRaw{
					Secret:  new("a3452d7e49cc6654f9b904749cc76089"),
					Address: new("https://lar.example.com"),
				},
			},
			wantError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateClient(tt.config)

			if tt.wantError == nil {
				require.NoError(t, err)
				return
			}

			if wantCfgErr, ok := errors.AsType[*ConfigError](tt.wantError); ok {
				var cfgErr *ConfigError
				require.ErrorAs(t, err, &cfgErr)
				require.Equal(t, wantCfgErr, cfgErr)
			} else {
				require.EqualError(t, err, tt.wantError.Error())
			}
		})
	}
}

func TestValidateTLSConfigStructure(t *testing.T) {
	tests := []struct {
		name      string
		config    *TLSConfigRaw
		wantError *FieldError
	}{
		{
			name:      "nil config",
			config:    nil,
			wantError: nil,
		},
		{
			name: "valid config",
			config: &TLSConfigRaw{
				CertificateFilePath: new("/path/to/cert"),
				KeyFilePath:         new("/path/to/key"),
			},
			wantError: nil,
		},
		{
			name: "no certificate path",
			config: &TLSConfigRaw{
				KeyFilePath: new("/path/to/key"),
			},
			wantError: fieldPtr("tls", ErrIncompleteSection,
				field("cert-file", ErrMissing),
			),
		},
		{
			name: "no key path",
			config: &TLSConfigRaw{
				CertificateFilePath: new("/path/to/cert"),
			},
			wantError: fieldPtr("tls", ErrIncompleteSection,
				field("key-file", ErrMissing),
			),
		},
		{
			name: "empty values",
			config: &TLSConfigRaw{
				CertificateFilePath: new(""),
				KeyFilePath:         new(""),
			},
			wantError: nil, // no structural errors
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTLSConfigStructure(tt.config)
			require.Equal(t, tt.wantError, err)
		})
	}
}

func TestValidateSSHConfigStructure(t *testing.T) {
	tests := []struct {
		name      string
		config    *SSHConfigRaw
		wantError *FieldError
	}{
		{
			name:      "nil config",
			config:    nil,
			wantError: nil,
		},
		{
			name: "valid config",
			config: &SSHConfigRaw{
				Port:             new(222),
				IdentityFilePath: new("/path/to/file"),
				User:             new("user"),
				OS:               new("linux"),
			},
			wantError: nil,
		},
		{
			name: "valid config no port",
			config: &SSHConfigRaw{
				IdentityFilePath: new("/path/to/file"),
				User:             new("user"),
				OS:               new("linux"),
			},
			wantError: nil, // port is optional
		},
		{
			name: "missing one field",
			config: &SSHConfigRaw{
				IdentityFilePath: new("/path/to/file"),
				OS:               new("linux"),
			},
			wantError: fieldPtr("ssh", ErrIncompleteSection,
				field("user", ErrMissing),
			),
		},
		{
			name: "missing two fields",
			config: &SSHConfigRaw{
				OS: new("linux"),
			},
			wantError: fieldPtr("ssh", ErrIncompleteSection,
				field("user", ErrMissing),
				field("identity-file", ErrMissing),
			),
		},
		{
			name:   "missing all fields",
			config: &SSHConfigRaw{},
			wantError: fieldPtr("ssh", ErrIncompleteSection,
				field("user", ErrMissing),
				field("identity-file", ErrMissing),
				field("os", ErrMissing),
			),
		},
		{
			name: "valid config no port",
			config: &SSHConfigRaw{
				IdentityFilePath: new(""),
				User:             new(""),
				OS:               new(""),
			},
			wantError: nil, // no structural errors
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateSSHConfigStructure(tt.config)
			require.Equal(t, tt.wantError, err)
		})
	}
}

func TestValidateGatewayStructure(t *testing.T) {
	tests := []struct {
		name      string
		config    GatewayConfigRaw
		wantError *ConfigError
	}{
		{
			name:   "empty config",
			config: GatewayConfigRaw{},
			wantError: configErr(
				field("server", ErrMissing),
				field("machines", ErrMissing),
			),
		},
		{
			name: "full valid config",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Secret:           new("super-secret"),
					Host:             new("0.0.0.0"),
					Broadcast:        new("255.255.255.255"),
					ARPInterfaceName: new("eth0"),
					Port:             new(8080),
					TLSConfig: &TLSConfigRaw{
						CertificateFilePath: new("/path/to/cert"),
						KeyFilePath:         new("path/to/key"),
					},
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
						MAC:     new("f0:3c:a1:aa:78:fa"),
						SSHConfig: &SSHConfigRaw{
							Port:             new(2222),
							User:             new("user"),
							IdentityFilePath: new("path/to/file"),
							OS:               new("linux"),
						},
					},
				},
			},
			wantError: nil,
		},
		{
			name: "minimal valid config",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Secret: new("super-secret"),
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
					},
				},
			},
			wantError: nil,
		},
		{
			name: "empty server",
			config: GatewayConfigRaw{
				Server: nil,
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
					},
				},
			},
			wantError: configErr(field("server", ErrMissing)),
		},
		{
			name: "missing server subfield",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Broadcast: new("255.255.255.255"),
					Port:      new(8080),
					TLSConfig: &TLSConfigRaw{
						CertificateFilePath: new("/path/to/cert"),
						KeyFilePath:         new("path/to/key"),
					},
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
					},
				},
			},
			wantError: configErr(
				field("server", ErrInvalidSection,
					field("secret", ErrMissing),
				),
			),
		},
		{
			name: "invalid tls config",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Secret: new("super-secret"),
					Host:   new("0.0.0.0"),
					TLSConfig: &TLSConfigRaw{
						CertificateFilePath: new("/path/to/cert"),
					},
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
					},
				},
			},
			wantError: configErr(
				field("server", ErrInvalidSection,
					field("tls", ErrIncompleteSection,
						field("key-file", ErrMissing),
					),
				),
			),
		},
		{
			name: "missing several in server",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Host:      new("0.0.0.0"),
					Broadcast: new("255.255.255.255"),
					Port:      new(8080),
					TLSConfig: &TLSConfigRaw{
						KeyFilePath: new("path/to/key"),
					},
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
					},
				},
			},
			wantError: configErr(
				field("server", ErrInvalidSection,
					field("secret", ErrMissing),
					field("tls", ErrIncompleteSection,
						field("cert-file", ErrMissing),
					),
				),
			),
		},
		{
			name: "empty machines",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Secret: new("super-secret"),
				},
				Machines: nil,
			},
			wantError: configErr(
				field("machines", ErrMissing),
			),
		},
		{
			name: "empty machine",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Secret: new("super-secret"),
				},
				Machines: map[string]*MachineRaw{
					"pc1": nil,
				},
			},
			wantError: configErr(
				field("machines", ErrInvalidSection,
					field("pc1", ErrInvalidSection,
						field("address", ErrMissing),
					),
				),
			),
		},
		{
			name: "several empty machines",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Secret: new("super-secret"),
				},
				Machines: map[string]*MachineRaw{
					"pc1": nil,
					"pc2": nil,
				},
			},
			wantError: configErr(
				field("machines", ErrInvalidSection,
					field("pc1", ErrInvalidSection,
						field("address", ErrMissing),
					),
					field("pc2", ErrInvalidSection,
						field("address", ErrMissing),
					),
				),
			),
		},
		{
			name: "invalid ssh config",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Secret: new("super-secret"),
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
						SSHConfig: &SSHConfigRaw{
							User: new("user"),
							OS:   new("linux"),
						},
					},
				},
			},
			wantError: configErr(
				field("machines", ErrInvalidSection,
					field("pc1", ErrInvalidSection,
						field("ssh", ErrIncompleteSection,
							field("identity-file", ErrMissing),
						),
					),
				),
			),
		},
		{
			name: "missing machine subfield",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Secret: new("super-secret"),
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						SSHConfig: &SSHConfigRaw{
							User:             new("user"),
							IdentityFilePath: new("/path/to/file"),
							OS:               new("linux"),
						},
					},
				},
			},
			wantError: configErr(
				field("machines", ErrInvalidSection,
					field("pc1", ErrInvalidSection,
						field("address", ErrMissing),
					),
				),
			),
		},
		{
			name: "missing several in machine",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Secret: new("super-secret"),
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						SSHConfig: &SSHConfigRaw{
							OS: new("linux"),
						},
					},
				},
			},
			wantError: configErr(
				field("machines", ErrInvalidSection,
					field("pc1", ErrInvalidSection,
						field("address", ErrMissing),
						field("ssh", ErrIncompleteSection,
							field("user", ErrMissing),
							field("identity-file", ErrMissing),
						),
					),
				),
			),
		},
		{
			name: "two valid machines",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Secret: new("super-secret"),
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
						SSHConfig: &SSHConfigRaw{
							User:             new("user"),
							IdentityFilePath: new("path/to/file"),
							OS:               new("linux"),
						},
					},
					"pc2": {
						Address: new("192.168.1.23"),
					},
				},
			},
			wantError: nil,
		},
		{
			name: "missing in several machines",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Secret: new("super-secret"),
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
						SSHConfig: &SSHConfigRaw{
							User: new("user"),
							OS:   new("linux"),
						},
					},
					"pc2": {
						SSHConfig: &SSHConfigRaw{
							User: new("user"),
						},
					},
				},
			},
			wantError: configErr(
				field("machines", ErrInvalidSection,
					field("pc1", ErrInvalidSection,
						field("ssh", ErrIncompleteSection,
							field("identity-file", ErrMissing),
						),
					),
					field("pc2", ErrInvalidSection,
						field("address", ErrMissing),
						field("ssh", ErrIncompleteSection,
							field("identity-file", ErrMissing),
							field("os", ErrMissing),
						),
					),
				),
			),
		},
		{
			name: "missing in server and machines",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Host:      new("0.0.0.0"),
					Broadcast: new("255.255.255.255"),
					TLSConfig: &TLSConfigRaw{
						KeyFilePath: new("path/to/key"),
					},
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						MAC: new("f0:3c:a1:aa:78:fa"),
						SSHConfig: &SSHConfigRaw{
							Port:             new(2222),
							User:             new("user"),
							IdentityFilePath: new("path/to/file"),
						},
					},
				},
			},
			wantError: configErr(
				field("server", ErrInvalidSection,
					field("secret", ErrMissing),
					field("tls", ErrIncompleteSection,
						field("cert-file", ErrMissing),
					),
				),
				field("machines", ErrInvalidSection,
					field("pc1", ErrInvalidSection,
						field("address", ErrMissing),
						field("ssh", ErrIncompleteSection,
							field("os", ErrMissing),
						),
					),
				),
			),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateGatewayStructure(tt.config)

			// machine subsection order is not guarantied
			// due to usage of maps, so we should sort it
			sortMachines(err)

			require.Equal(t, tt.wantError, err)
		})
	}
}

func TestValidateGatewaySemantics(t *testing.T) {
	tests := []struct {
		name      string
		config    GatewayConfigRaw
		wantError *ConfigError
	}{
		{
			name:   "empty config",
			config: GatewayConfigRaw{},
		},
		{
			name: "full valid config",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Secret:           new("123456789-123456789-123456789-12"),
					Host:             new("0.0.0.0"),
					Broadcast:        new("255.255.255.255"),
					ARPInterfaceName: new("eth0"),
					Port:             new(8080),
					TLSConfig: &TLSConfigRaw{
						CertificateFilePath: new("path/to/cert"),
						KeyFilePath:         new("path/to/key"),
					},
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
						MAC:     new("f0:3c:a1:aa:78:fa"),
						SSHConfig: &SSHConfigRaw{
							Port:             new(2222),
							User:             new("user"),
							IdentityFilePath: new("path/to/file"),
							OS:               new("linux"),
						},
					},
				},
			},
			wantError: nil,
		},
		{
			name: "full valid config several machines",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Secret:           new("123456789-123456789-123456789-12"),
					Host:             new("0.0.0.0"),
					Broadcast:        new("255.255.255.255"),
					ARPInterfaceName: new("eth0"),
					Port:             new(8080),
					TLSConfig: &TLSConfigRaw{
						CertificateFilePath: new("path/to/cert"),
						KeyFilePath:         new("path/to/key"),
					},
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
						MAC:     new("f0:3c:a1:aa:78:fa"),
						SSHConfig: &SSHConfigRaw{
							Port:             new(2222),
							User:             new("user"),
							IdentityFilePath: new("path/to/file"),
							OS:               new("linux"),
						},
					},
					"pc2": {
						Address: new("192.168.1.25"),
						MAC:     new("35:5c:e9:e7:5d:a5"),
						SSHConfig: &SSHConfigRaw{
							Port:             new(2222),
							User:             new("alice"),
							IdentityFilePath: new("path/to/file"),
							OS:               new("windows"),
						},
					},
					"pc3": {
						Address: new("192.168.1.29"),
						MAC:     new("75:e8:87:2f:83:a5"),
						SSHConfig: &SSHConfigRaw{
							Port:             new(2222),
							User:             new("bob"),
							IdentityFilePath: new("path/to/file"),
							OS:               new("mac"),
						},
					},
				},
			},
			wantError: nil,
		},
		{
			name: "all invalid values 1 step",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Secret:           new(""),
					Host:             new(""),
					Broadcast:        new(""),
					ARPInterfaceName: new(""),
					Port:             new(808080),
					TLSConfig: &TLSConfigRaw{
						CertificateFilePath: new(""),
						KeyFilePath:         new(""),
					},
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new(""),
						MAC:     new(""),
						SSHConfig: &SSHConfigRaw{
							Port:             new(222222),
							User:             new(""),
							IdentityFilePath: new(""),
							OS:               new(""),
						},
					},
				},
			},
			wantError: configErr(
				field("server", ErrInvalidSection,
					field("secret", ErrEmptyValue),
					field("host", ErrEmptyValue),
					field("broadcast", ErrEmptyValue),
					field("arp-interface", ErrEmptyValue),
					field("port", ErrInvalidValue),
					field("tls", ErrInvalidSection,
						field("cert-file", ErrEmptyValue),
						field("key-file", ErrEmptyValue),
					),
				),
				field("machines", ErrInvalidSection,
					field("pc1", ErrInvalidSection,
						field("address", ErrEmptyValue),
						field("mac", ErrEmptyValue),
						field("ssh", ErrInvalidSection,
							field("port", ErrInvalidValue),
							field("user", ErrEmptyValue),
							field("identity-file", ErrEmptyValue),
							field("os", ErrEmptyValue),
						),
					),
				),
			),
		},
		{
			name: "all invalid values 2 step",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Secret:    new("too-short"),
					Host:      new("invalid-ip"),
					Broadcast: new("invalid-ip"),
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("invalid-ip"),
						MAC:     new("invalid-mac"),
						SSHConfig: &SSHConfigRaw{
							OS: new("invalid-os"),
						},
					},
				},
			},
			wantError: configErr(
				field("server", ErrInvalidSection,
					field("secret", ErrTooShort),
					field("host", ErrInvalidFormat),
					field("broadcast", ErrInvalidFormat),
				),
				field("machines", ErrInvalidSection,
					field("pc1", ErrInvalidSection,
						field("address", ErrInvalidFormat),
						field("mac", ErrInvalidFormat),
						field("ssh", ErrInvalidSection,
							field("os", ErrInvalidValue),
						),
					),
				),
			),
		},
		{
			name: "nil leaf values",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					TLSConfig: &TLSConfigRaw{},
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						SSHConfig: &SSHConfigRaw{},
					},
				},
			},
			wantError: nil,
		},
		{
			name: "nil ssh and tls",
			config: GatewayConfigRaw{
				Server: &ServerRaw{
					Secret:    new("123456789-123456789-123456789-12"),
					Broadcast: new("255.255.255.255"),
					Port:      new(8080),
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
						MAC:     new("f0:3c:a1:aa:78:fa"),
					},
				},
			},
			wantError: nil,
		},
		{
			name: "errors in several machines",
			config: GatewayConfigRaw{
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("invalid-ip"),
						MAC:     new("f0:3c:a1:aa:78:fa"),
						SSHConfig: &SSHConfigRaw{
							User: new("user"),
							OS:   new("invalid-os"),
						},
					},
					"pc2": {
						Address: new("192.168.1.25"),
						MAC:     new("invalid-mac"),
						SSHConfig: &SSHConfigRaw{
							Port:             new(2222),
							User:             new(""),
							IdentityFilePath: new("path/to/file"),
							OS:               new(""),
						},
					},
					"pc3": {
						Address: new(""),
						MAC:     new(""),
						SSHConfig: &SSHConfigRaw{
							User:             new(""),
							IdentityFilePath: new(""),
							OS:               new("ivnalid-os"),
						},
					},
				},
			},
			wantError: configErr(
				field("machines", ErrInvalidSection,
					field("pc1", ErrInvalidSection,
						field("address", ErrInvalidFormat),
						field("ssh", ErrInvalidSection,
							field("os", ErrInvalidValue),
						),
					),
					field("pc2", ErrInvalidSection,
						field("mac", ErrInvalidFormat),
						field("ssh", ErrInvalidSection,
							field("user", ErrEmptyValue),
							field("os", ErrEmptyValue),
						),
					),
					field("pc3", ErrInvalidSection,
						field("address", ErrEmptyValue),
						field("mac", ErrEmptyValue),
						field("ssh", ErrInvalidSection,
							field("user", ErrEmptyValue),
							field("identity-file", ErrEmptyValue),
							field("os", ErrInvalidValue),
						),
					),
				),
			),
		},
		{
			name: "nil machine",
			config: GatewayConfigRaw{
				Machines: map[string]*MachineRaw{"pc1": nil},
			},
			wantError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateGatewaySemantics(tt.config)

			// machine subsection order is not guarantied
			// due to usage of maps, so we should sort it
			sortMachines(err)

			require.Equal(t, tt.wantError, err)
		})
	}
}

func TestValidateGateway(t *testing.T) {
	tests := []struct {
		name      string
		config    *GatewayConfigRaw
		wantError error
	}{
		{
			name:      "nil config",
			config:    nil,
			wantError: ErrNilConfig,
		},
		{
			name: "full valid config",
			config: &GatewayConfigRaw{
				Server: &ServerRaw{
					Secret:           new("123456789-123456789-123456789-12"),
					Host:             new("0.0.0.0"),
					Broadcast:        new("255.255.255.255"),
					ARPInterfaceName: new("eth0"),
					Port:             new(8080),
					TLSConfig: &TLSConfigRaw{
						CertificateFilePath: new("path/to/cert"),
						KeyFilePath:         new("path/to/key"),
					},
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
						MAC:     new("f0:3c:a1:aa:78:fa"),
						SSHConfig: &SSHConfigRaw{
							Port:             new(2222),
							User:             new("user"),
							IdentityFilePath: new("path/to/file"),
							OS:               new("linux"),
						},
					},
				},
			},
			wantError: nil,
		},
		{
			name: "only structural errors",
			config: &GatewayConfigRaw{
				Server: &ServerRaw{
					Host:             new("0.0.0.0"),
					Broadcast:        new("255.255.255.255"),
					ARPInterfaceName: new("eth0"),
					Port:             new(8080),
					TLSConfig: &TLSConfigRaw{
						KeyFilePath: new("path/to/key"),
					},
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
						MAC:     new("f0:3c:a1:aa:78:fa"),
						SSHConfig: &SSHConfigRaw{
							Port:             new(2222),
							IdentityFilePath: new("path/to/file"),
						},
					},
				},
			},
			wantError: configErr(
				field("server", ErrInvalidSection,
					field("secret", ErrMissing),
					field("tls", ErrIncompleteSection,
						field("cert-file", ErrMissing),
					),
				),
				field("machines", ErrInvalidSection,
					field("pc1", ErrInvalidSection,
						field("ssh", ErrIncompleteSection,
							field("user", ErrMissing),
							field("os", ErrMissing),
						),
					),
				),
			),
		},
		{
			name: "only semantic errors",
			config: &GatewayConfigRaw{
				Server: &ServerRaw{
					Secret:           new("too-short"),
					Host:             new("invlaid-ip"),
					ARPInterfaceName: new(""),
					Port:             new(8080),
					TLSConfig: &TLSConfigRaw{
						CertificateFilePath: new(""),
						KeyFilePath:         new("path/to/key"),
					},
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("invalid-ip"),
						MAC:     new(""),
						SSHConfig: &SSHConfigRaw{
							Port:             new(2222),
							User:             new("user"),
							IdentityFilePath: new(""),
							OS:               new("invalid-os"),
						},
					},
				},
			},
			wantError: configErr(
				field("server", ErrInvalidSection,
					field("secret", ErrTooShort),
					field("host", ErrInvalidFormat),
					field("arp-interface", ErrEmptyValue),
					field("tls", ErrInvalidSection,
						field("cert-file", ErrEmptyValue),
					),
				),
				field("machines", ErrInvalidSection,
					field("pc1", ErrInvalidSection,
						field("address", ErrInvalidFormat),
						field("mac", ErrEmptyValue),
						field("ssh", ErrInvalidSection,
							field("identity-file", ErrEmptyValue),
							field("os", ErrInvalidValue),
						),
					),
				),
			),
		},
		{
			name: "structural and semantic errors",
			config: &GatewayConfigRaw{
				Server: &ServerRaw{
					Host:      new("invalid-ip"),
					Broadcast: new(""),
					Port:      new(808080),
					TLSConfig: &TLSConfigRaw{
						CertificateFilePath: new(""),
					},
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
						MAC:     new(""),
						SSHConfig: &SSHConfigRaw{
							Port:             new(222222),
							User:             new(""),
							IdentityFilePath: new("path/to/file"),
							OS:               new("mac"),
						},
					},
				},
			},
			wantError: configErr(
				field("server", ErrInvalidSection,
					field("secret", ErrMissing),
					field("tls", ErrIncompleteSection, // order is weird. It explains by the fact that
						field("key-file", ErrMissing), // semanticErrors merge INTO structuralErrors
						field("cert-file", ErrEmptyValue),
					),
					field("host", ErrInvalidFormat),
					field("broadcast", ErrEmptyValue),
					field("port", ErrInvalidValue),
				),
				field("machines", ErrInvalidSection,
					field("pc1", ErrInvalidSection,
						field("mac", ErrEmptyValue),
						field("ssh", ErrInvalidSection,
							field("port", ErrInvalidValue),
							field("user", ErrEmptyValue),
						),
					),
				),
			),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateGateway(tt.config)
			// require.Equal(t, tt.wantError, err)

			if wantConfigErr, ok := errors.AsType[*ConfigError](tt.wantError); ok {
				var gotConfigErr *ConfigError
				require.ErrorAs(t, err, &gotConfigErr)
				require.Equal(t, wantConfigErr, gotConfigErr)
			} else if err != nil {
				require.ErrorIs(t, err, ErrNilConfig)
			} else {
				require.Nil(t, err)
			}
		})
	}
}
