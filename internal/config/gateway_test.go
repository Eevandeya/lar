package config

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseOS(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantOS    OS
		wantError bool
	}{
		{
			name:   "windows full",
			input:  "windows",
			wantOS: OSWindows,
		},
		{
			name:   "windows short",
			input:  "win",
			wantOS: OSWindows,
		},
		{
			name:   "macos full",
			input:  "macos",
			wantOS: OSMacOS,
		},
		{
			name:   "macos short",
			input:  "mac",
			wantOS: OSMacOS,
		},
		{
			name:   "linux",
			input:  "linux",
			wantOS: OSLinux,
		},
		{
			name:   "diffrent case letters",
			input:  "LInUx",
			wantOS: OSLinux,
		},
		{
			name:   "unsupported os",
			input:  "LInUx",
			wantOS: OSLinux,
		},
		{
			name:      "unsupported os",
			input:     "ios",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			os, err := parseOS(tt.input)

			if tt.wantError {
				require.Empty(t, os)
				require.EqualError(t, err, fmt.Sprintf("unsupported OS: %q", tt.input))
			} else {
				require.NoError(t, err)
				require.Equal(t, tt.wantOS, os)
			}
		})
	}
}
