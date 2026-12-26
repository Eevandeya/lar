package config

import (
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func parseMAC(s string) net.HardwareAddr {
	mac, _ := net.ParseMAC(s)
	return mac
}

func TestDecodeGateway(t *testing.T) {
	t.Run("valid data", func(t *testing.T) {
		data := `
server:
  secret: super-secret
  host: 0.0.0.0
  broadcast: 192.168.1.255
  arp-interface: eth0
  port: 8080
  tls:
    cert-file: /path/to/cert
    key-file: /path/to/key

machines:
  pc1:
    address: 192.168.1.104
    mac: bc:52:47:18:02:cd
    ssh:
      port: 22
      user: user
      identity-file: /path/to/file
      os: linux
`

		wantCfg := &GatewayConfigRaw{
			Server: &ServerRaw{
				Secret:           new("super-secret"),
				Host:             new("0.0.0.0"),
				Broadcast:        new("192.168.1.255"),
				ARPInterfaceName: new("eth0"),
				Port:             new(8080),
				TLSConfig: &TLSConfigRaw{
					CertificateFilePath: new("/path/to/cert"),
					KeyFilePath:         new("/path/to/key"),
				},
			},
			Machines: map[string]*MachineRaw{
				"pc1": {
					Address: new("192.168.1.104"),
					MAC:     new("bc:52:47:18:02:cd"),
					SSHConfig: &SSHConfigRaw{
						Port:             new(22),
						User:             new("user"),
						IdentityFilePath: new("/path/to/file"),
						OS:               new("linux"),
					},
				},
			},
		}
		cfg, err := decodeGateway([]byte(data))
		require.NoError(t, err)
		require.Equal(t, wantCfg, cfg)
	})

	t.Run("parse error", func(t *testing.T) {
		data := []byte("server: [")
		var parseErr *ParseError
		_, err := decodeGateway([]byte(data))
		require.ErrorAs(t, err, &parseErr)
	})

	t.Run("bad field type", func(t *testing.T) {
		data := []byte("server: foo")
		var parseErr *ParseError
		_, err := decodeGateway([]byte(data))
		require.ErrorAs(t, err, &parseErr)
	})

	t.Run("empty data", func(t *testing.T) {
		data := []byte("")
		cfg, err := decodeGateway([]byte(data))
		require.NoError(t, err)
		require.Nil(t, cfg.Server)
		require.Nil(t, cfg.Machines)
	})
}

func TestBuildTLSConfig(t *testing.T) {
	t.Run("nil config", func(t *testing.T) {
		got := buildTLSConfig(nil)
		require.Nil(t, got)
	})

	t.Run("valid config", func(t *testing.T) {
		raw := &TLSConfigRaw{
			CertificateFilePath: new("/path/to/cert"),
			KeyFilePath:         new("/path/to/key"),
		}

		got := buildTLSConfig(raw)

		require.Equal(t, &TLSConfig{
			CertificateFilePath: "/path/to/cert",
			KeyFilePath:         "/path/to/key",
		}, got)
	})
}

func TestBuildSSHConfig(t *testing.T) {
	t.Run("nil config", func(t *testing.T) {
		got := buildSSHConfig(nil)
		require.Nil(t, got)
	})

	t.Run("valid with default port", func(t *testing.T) {
		raw := &SSHConfigRaw{
			User:             new("user"),
			IdentityFilePath: new("/path/to/file"),
			OS:               new("linux"),
		}
		got := buildSSHConfig(raw)
		want := &SSHConfig{
			User:             "user",
			Port:             22,
			IdentityFilePath: "/path/to/file",
			OS:               OSLinux,
		}
		require.Equal(t, want, got)
	})

	t.Run("valid config", func(t *testing.T) {
		raw := &SSHConfigRaw{
			User:             new("user"),
			Port:             new(2222),
			IdentityFilePath: new("/path/to/file"),
			OS:               new("linux"),
		}
		got := buildSSHConfig(raw)
		want := &SSHConfig{
			User:             "user",
			Port:             2222,
			IdentityFilePath: "/path/to/file",
			OS:               OSLinux,
		}
		require.Equal(t, want, got)
	})
}

func TestBuildGateway(t *testing.T) {
	tests := []struct {
		name                    string
		rawConfig               *GatewayConfigRaw
		wantConfig              *GatewayConfig
		wantNoCapabilitiesError *NoCapabilitiesErr
	}{
		{
			name: "full config",
			rawConfig: &GatewayConfigRaw{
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
			wantConfig: &GatewayConfig{
				Server: Server{
					Secret:           "123456789-123456789-123456789-12",
					Host:             net.ParseIP("0.0.0.0"),
					Broadcast:        net.ParseIP("255.255.255.255"),
					ARPInterfaceName: new("eth0"),
					Port:             8080,
					TLSConfig: &TLSConfig{
						CertificateFilePath: "path/to/cert",
						KeyFilePath:         "path/to/key",
					},
				},
				Machines: map[string]*Machine{
					"pc1": {
						Name:    "pc1",
						Address: net.ParseIP("192.168.1.22"),
						MAC:     parseMAC("f0:3c:a1:aa:78:fa"),
						SSHConfig: &SSHConfig{
							Port:             2222,
							User:             "user",
							IdentityFilePath: "path/to/file",
							OS:               OSLinux,
						},
						Capabilities: MachineCapabilities{
							Status:   true,
							Wake:     true,
							Shutdown: true,
						},
					},
				},
			},
		},
		{
			name: "minimal config",
			rawConfig: &GatewayConfigRaw{
				Server: &ServerRaw{
					Secret: new("123456789-123456789-123456789-12"),
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
						MAC:     new("f0:3c:a1:aa:78:fa"),
					},
				},
			},
			wantConfig: &GatewayConfig{
				Server: Server{
					Secret:    "123456789-123456789-123456789-12",
					Host:      net.ParseIP("0.0.0.0"),
					Broadcast: net.ParseIP("192.168.1.255"),
					Port:      8080,
				},
				Machines: map[string]*Machine{
					"pc1": {
						Name:    "pc1",
						Address: net.ParseIP("192.168.1.22"),
						MAC:     parseMAC("f0:3c:a1:aa:78:fa"),
						Capabilities: MachineCapabilities{
							Status:   false,
							Wake:     true,
							Shutdown: false,
						},
					},
				},
			},
		},
		{
			name: "all capabilities machine",
			rawConfig: &GatewayConfigRaw{
				Server: &ServerRaw{
					Secret:           new("123456789-123456789-123456789-12"),
					ARPInterfaceName: new("eth0"),
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
						MAC:     new("f0:3c:a1:aa:78:fa"),
						SSHConfig: &SSHConfigRaw{
							User:             new("user"),
							IdentityFilePath: new("path/to/file"),
							OS:               new("linux"),
						},
					},
				},
			},
			wantConfig: &GatewayConfig{
				Server: Server{
					Secret:           "123456789-123456789-123456789-12",
					ARPInterfaceName: new("eth0"),
					Host:             net.ParseIP("0.0.0.0"),
					Broadcast:        net.ParseIP("192.168.1.255"),
					Port:             8080,
				},
				Machines: map[string]*Machine{
					"pc1": {
						Name:    "pc1",
						Address: net.ParseIP("192.168.1.22"),
						MAC:     parseMAC("f0:3c:a1:aa:78:fa"),
						SSHConfig: &SSHConfig{
							User:             "user",
							Port:             22,
							IdentityFilePath: "path/to/file",
							OS:               OSLinux,
						},
						Capabilities: MachineCapabilities{
							Status:   true,
							Wake:     true,
							Shutdown: true,
						},
					},
				},
			},
		},
		{
			name: "some capabilities machine",
			rawConfig: &GatewayConfigRaw{
				Server: &ServerRaw{
					Secret: new("123456789-123456789-123456789-12"),
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
						MAC:     new("f0:3c:a1:aa:78:fa"),
						SSHConfig: &SSHConfigRaw{
							User:             new("user"),
							IdentityFilePath: new("path/to/file"),
							OS:               new("linux"),
						},
					},
				},
			},
			wantConfig: &GatewayConfig{
				Server: Server{
					Secret:    "123456789-123456789-123456789-12",
					Host:      net.ParseIP("0.0.0.0"),
					Broadcast: net.ParseIP("192.168.1.255"),
					Port:      8080,
				},
				Machines: map[string]*Machine{
					"pc1": {
						Name:    "pc1",
						Address: net.ParseIP("192.168.1.22"),
						MAC:     parseMAC("f0:3c:a1:aa:78:fa"),
						SSHConfig: &SSHConfig{
							User:             "user",
							Port:             22,
							IdentityFilePath: "path/to/file",
							OS:               OSLinux,
						},
						Capabilities: MachineCapabilities{
							Status:   false,
							Wake:     true,
							Shutdown: true,
						},
					},
				},
			},
		},
		{
			name: "no capabilities machine",
			rawConfig: &GatewayConfigRaw{
				Server: &ServerRaw{
					Secret: new("123456789-123456789-123456789-12"),
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
					},
				},
			},
			wantNoCapabilitiesError: &NoCapabilitiesErr{
				Machines: []string{"pc1"},
			},
		},
		{
			name: "multible no capabilities machines",
			rawConfig: &GatewayConfigRaw{
				Server: &ServerRaw{
					Secret: new("123456789-123456789-123456789-12"),
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
					},
					"pc2": {
						Address: new("192.168.1.23"),
					},
				},
			},
			wantNoCapabilitiesError: &NoCapabilitiesErr{
				Machines: []string{"pc1", "pc2"},
			},
		},
		{
			name: "machines with and without capabilities",
			rawConfig: &GatewayConfigRaw{
				Server: &ServerRaw{
					Secret: new("123456789-123456789-123456789-12"),
				},
				Machines: map[string]*MachineRaw{
					"pc1": {
						Address: new("192.168.1.22"),
					},
					"pc2": {
						Address: new("192.168.1.23"),
						SSHConfig: &SSHConfigRaw{
							User:             new("user"),
							IdentityFilePath: new("path/to/file"),
							OS:               new("linux"),
						},
					},
					"pc3": {
						Address: new("192.168.1.24"),
					},
					"pc4": {
						Address: new("192.168.1.25"),
						MAC:     new("30:99:28:da:f3:4b"),
					},
				},
			},
			wantNoCapabilitiesError: &NoCapabilitiesErr{
				Machines: []string{"pc1", "pc3"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := buildGateway(tt.rawConfig)

			if tt.wantNoCapabilitiesError == nil {
				require.Nil(t, err)
				require.Equal(t, tt.wantConfig, got)
			} else {
				var gotCapErr NoCapabilitiesErr
				require.Nil(t, got)
				require.ErrorAs(t, err, &gotCapErr)

				// sort slice because it is the result
				// of map traversal, which order is not
				// guaranteed
				slices.Sort(gotCapErr.Machines)

				require.Equal(t, tt.wantNoCapabilitiesError, &gotCapErr)
			}
		})
	}
}

func TestLoadGateway(t *testing.T) {
	t.Run("read file error", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, "nonexistent-dir/config.yml")
		cfg, err := LoadGateway(path)

		require.Nil(t, cfg)
		require.Error(t, err)

		require.ErrorIs(t, err, fs.ErrNotExist)
		var wrappedErr *Error
		require.ErrorAs(t, err, &wrappedErr)
		var pathErr *os.PathError
		require.ErrorAs(t, err, &pathErr)
	})

	t.Run("parsing error", func(t *testing.T) {
		data := "server: ["
		path := createTestConfig(t, data)
		cfg, err := LoadGateway(path)

		require.Nil(t, cfg)
		require.Error(t, err)

		var wrappedErr *Error
		require.ErrorAs(t, err, &wrappedErr)
		var parseErr *ParseError
		require.ErrorAs(t, err, &parseErr)
	})

	t.Run("empty file", func(t *testing.T) {
		data := "# empty"
		path := createTestConfig(t, data)
		cfg, err := LoadGateway(path)

		wantConfigErr := configErr(
			field("server", ErrMissing),
			field("machines", ErrMissing),
		)

		require.Nil(t, cfg)
		require.Error(t, err)

		var wrappedErr *Error
		require.ErrorAs(t, err, &wrappedErr)
		var configErr *ConfigError
		require.ErrorAs(t, err, &configErr)

		require.Equal(t, wantConfigErr, configErr)
	})

	t.Run("validation error", func(t *testing.T) {
		data := `
server:
  secret: short-secret
  host: 0.0.0.0
  broadcast: 192.168.1.255
  arp-interface: eth0
  port: 8080
  tls:
    cert-file: /path/to/cert
    key-file: /path/to/key

machines:
  pc1:
    address: 192.168.1.104
    mac: bc:52:47:18:02:cd
    ssh:
      port: 22
      user: user
      identity-file: /path/to/file
      os: linux
`

		wantConfigErr := configErr(
			field("server", ErrInvalidSection,
				field("secret", ErrTooShort),
			),
		)

		path := createTestConfig(t, data)
		cfg, err := LoadGateway(path)

		require.Nil(t, cfg)
		require.Error(t, err)

		var wrappedErr *Error
		require.ErrorAs(t, err, &wrappedErr)
		var configErr *ConfigError
		require.ErrorAs(t, err, &configErr)

		require.Equal(t, wantConfigErr, configErr)
	})

	t.Run("build error", func(t *testing.T) {
		data := `
server:
  secret: 7d9d94015a42c412b05321554037e7c7c4223feae2c642dc61c496d915c4de37
  host: 0.0.0.0
  broadcast: 192.168.1.255
  arp-interface: eth0

machines:
  pc1:
    address: 192.168.1.104
`

		wantNoCapErr := NoCapabilitiesErr{
			Machines: []string{"pc1"},
		}

		path := createTestConfig(t, data)
		cfg, err := LoadGateway(path)

		require.Nil(t, cfg)
		require.Error(t, err)

		var wrappedErr *Error
		require.ErrorAs(t, err, &wrappedErr)
		var noCapErr NoCapabilitiesErr
		require.ErrorAs(t, err, &noCapErr)

		require.Equal(t, wantNoCapErr, noCapErr)
	})

	t.Run("happy path", func(t *testing.T) {
		data := `
server:
  secret: 7d9d94015a42c412b05321554037e7c7c4223feae2c642dc61c496d915c4de37
  host: 0.0.0.0
  arp-interface: eth0

machines:
  pc1:
    address: 192.168.1.104
    mac: bc:52:47:18:02:cd
`
		wantConfig := &GatewayConfig{
			Server: Server{
				Secret:           "7d9d94015a42c412b05321554037e7c7c4223feae2c642dc61c496d915c4de37",
				Host:             net.ParseIP("0.0.0.0"),
				Broadcast:        net.ParseIP("192.168.1.255"),
				ARPInterfaceName: new("eth0"),
				Port:             8080,
			},
			Machines: map[string]*Machine{
				"pc1": {
					Name:    "pc1",
					Address: net.ParseIP("192.168.1.104"),
					MAC:     parseMAC("bc:52:47:18:02:cd"),
					Capabilities: MachineCapabilities{
						Wake:     true,
						Status:   true,
						Shutdown: false,
					},
				},
			},
		}

		path := createTestConfig(t, data)
		cfg, err := LoadGateway(path)

		require.NoError(t, err)
		require.Equal(t, wantConfig, cfg)
	})
}
