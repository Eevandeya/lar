package ssh

import (
	"net"
	"os"
	"strconv"

	"github.com/eevandeya/lar/internal/config"
)

func Shutdown(cfg Config) error {
	return shutdown(cfg, ClientProvider(NewSSHClient))
}

func shutdown(cfg Config, provider ClientProvider) error {
	key, err := os.ReadFile(cfg.KeyPath)
	if err != nil {
		return err
	}

	addr := net.JoinHostPort(cfg.IP.String(), strconv.FormatUint(uint64(cfg.SSHPort), 10))
	client, err := provider(addr, cfg.User, key)
	if err != nil {
		return err
	}
	defer func() {
		_ = client.Close()
	}()

	session, err := client.NewSession()
	if err != nil {
		return err
	}
	defer func() {
		_ = session.Close()
	}()

	err = session.Run(shutdownCommand(cfg.OS))
	if err != nil {
		return err
	}

	return nil
}

func shutdownCommand(os config.OS) string {
	switch os {
	case config.OSLinux, config.OSMacOS:
		return "sudo shutdown -h now"
	case config.OSWindows:
		return "shutdown /s /t 0"
	default:
		panic("unsupported OS")
	}
}
