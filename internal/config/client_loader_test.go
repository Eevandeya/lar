package config

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func createTestConfig(t *testing.T, config string) string {
	t.Helper()

	testDir := t.TempDir()
	configPath := filepath.Join(testDir, "config.yml")

	file, err := os.Create(configPath)
	if err != nil {
		t.Fatalf("error creating file: %v", err)
	}
	_, err = file.WriteString(config)
	if err != nil {
		t.Fatalf("error writing to file: %v", err)
	}
	_ = file.Close()

	return configPath
}

func TestDecodeClient(t *testing.T) {
	t.Run("Valid data", func(t *testing.T) {
		data := `
gateway:
  address: https://lar.example.com
  secret: secret
`
		cfg, err := decodeClient([]byte(data))
		require.NoError(t, err)
		require.NotNil(t, cfg.Gateway)
		require.NotNil(t, cfg.Gateway.Address)
		require.NotNil(t, cfg.Gateway.Secret)
		require.Equal(t, "https://lar.example.com", *cfg.Gateway.Address)
		require.Equal(t, "secret", *cfg.Gateway.Secret)
	})

	t.Run("Parse error", func(t *testing.T) {
		data := []byte("gateway: [")
		var parseErr *ParseError
		_, err := decodeClient([]byte(data))
		require.ErrorAs(t, err, &parseErr)
	})

	t.Run("bad field type", func(t *testing.T) {
		data := []byte("gateway: foo")
		var parseErr *ParseError
		_, err := decodeClient([]byte(data))
		require.ErrorAs(t, err, &parseErr)
	})

	t.Run("Empty data", func(t *testing.T) {
		data := []byte("")
		cfg, err := decodeClient([]byte(data))
		require.NoError(t, err)
		require.Nil(t, cfg.Gateway)
	})
}

func TestBuildClient(t *testing.T) {
	t.Run("happy path", func(t *testing.T) {
		raw := ClientConfigRaw{
			Gateway: &GatewayRaw{
				Address: new("https://lar.example.com"),
				Secret:  new("secret"),
			},
		}

		wantCfg := ClientConfig{
			Gateway: Gateway{
				Address: "https://lar.example.com",
				Secret:  "secret",
			},
		}

		cfg := buildClient(&raw)
		require.Equal(t, wantCfg, *cfg)
	})
}

func TestLoadClient(t *testing.T) {
	t.Run("read file error", func(t *testing.T) {
		tmpDir := t.TempDir()
		path := filepath.Join(tmpDir, "nonexistent-dir/config.yml")
		cfg, err := LoadClient(path)

		require.Nil(t, cfg)
		require.Error(t, err)

		require.ErrorIs(t, err, fs.ErrNotExist)
		var wrappedErr *Error
		require.ErrorAs(t, err, &wrappedErr)
		var pathErr *os.PathError
		require.ErrorAs(t, err, &pathErr)
	})

	t.Run("parsing error", func(t *testing.T) {
		config := "gateway: ["
		path := createTestConfig(t, config)
		cfg, err := LoadClient(path)

		require.Nil(t, cfg)
		require.Error(t, err)

		var wrappedErr *Error
		require.ErrorAs(t, err, &wrappedErr)
		var parseErr *ParseError
		require.ErrorAs(t, err, &parseErr)
	})

	t.Run("empty file", func(t *testing.T) {
		config := "# empty"
		path := createTestConfig(t, config)
		cfg, err := LoadClient(path)

		wantConfigErr := configErr(
			field("gateway", ErrMissing),
		)

		require.Nil(t, cfg)
		require.Error(t, err)

		var wrappedErr *Error
		require.ErrorAs(t, err, &wrappedErr)
		var configErr *ConfigError
		require.ErrorAs(t, err, &configErr)

		require.Equal(t, wantConfigErr, configErr)
	})

	t.Run("missing required field", func(t *testing.T) {
		config := `
gateway:
  address: https://lar.example.com
  # no secret
`
		path := createTestConfig(t, config)
		cfg, err := LoadClient(path)

		wantConfigErr := configErr(
			field("gateway", ErrInvalidSection,
				field("secret", ErrMissing),
			),
		)

		require.Nil(t, cfg)
		require.Error(t, err)

		var wrappedErr *Error
		require.ErrorAs(t, err, &wrappedErr)
		var configErr *ConfigError
		require.ErrorAs(t, err, &configErr)

		require.Equal(t, wantConfigErr, configErr)
	})

	t.Run("happy path", func(t *testing.T) {
		config := `
gateway:
  address: https://lar.example.com
  secret: 8c8007f18d2426db68105a31c6fcc13756d4ecc77b87d888f3fb093c90b9001e
`
		path := createTestConfig(t, config)
		cfg, err := LoadClient(path)

		wantCfg := ClientConfig{
			Gateway: Gateway{
				Address: "https://lar.example.com",
				Secret:  "8c8007f18d2426db68105a31c6fcc13756d4ecc77b87d888f3fb093c90b9001e",
			},
		}

		require.NoError(t, err)
		require.Equal(t, wantCfg, *cfg)
	})
}
