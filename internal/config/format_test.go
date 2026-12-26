package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFormatConfigError(t *testing.T) {
	tests := []struct {
		name       string
		inputError *ConfigError
		wantOutput string
	}{
		{
			name: "every error",
			inputError: configErr(
				field("server", ErrInvalidSection,
					field("secret", ErrTooShort),
					field("host", ErrInvalidFormat),
					field("broadcast", ErrInvalidFormat),
					field("arp-interface", ErrEmptyValue),
					field("port", ErrInvalidValue),
					field("tls", ErrIncompleteSection,
						field("cert-file", ErrMissing),
						field("key-file", ErrEmptyValue),
					),
				),
				field("machines", ErrInvalidSection,
					field("pc1", ErrInvalidSection,
						field("address", ErrMissing),
						field("mac", ErrEmptyValue),
						field("ssh", ErrIncompleteSection,
							field("port", ErrInvalidValue),
							field("user", ErrMissing),
							field("identity-file", ErrEmptyValue),
							field("os", ErrInvalidValue),
						),
					),
				),
			),
			wantOutput: `invalid config:
  server:
    secret: value is too short
    host: invalid format
    broadcast: invalid format
    arp-interface: empty value
    port: invalid value
    tls: section is incomplete
      cert-file: missing required value
      key-file: empty value
  machines:
    pc1:
      address: missing required value
      mac: empty value
      ssh: section is incomplete
        port: invalid value
        user: missing required value
        identity-file: empty value
        os: invalid value`,
		},
		{
			name:       "emtpy error",
			inputError: configErr(),
			wantOutput: "invalid config",
		},
		{
			name:       "nil error",
			inputError: nil,
			wantOutput: "",
		},
		{
			name: "nil field error",
			inputError: configErr(
				field("server", nil,
					field("secret", ErrTooShort),
				),
			),
			wantOutput: `invalid config:
  server:
    secret: value is too short`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FormatConfigError(tt.inputError)
			require.Equal(t, tt.wantOutput, got)
		})
	}
}
