package ssh

import (
	"net"

	"github.com/eevandeya/lar/internal/config"
)

type Config struct {
	IP      net.IP
	SSHPort uint16
	KeyPath string
	User    string
	OS      config.OS
}
