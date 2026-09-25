package config

import (
	"fmt"
	"net"
	"strings"
)

type GatewayConfig struct {
	Machines map[string]*Machine
	Server   Server
}

type SSHConfig struct {
	User             string
	IdentityFilePath string
	Port             uint16
	OS               OS
}

type TLSConfig struct {
	CertificateFilePath string
	KeyFilePath         string
}

type MachineCapabilities struct {
	Wake     bool
	Status   bool
	Shutdown bool
}

type Machine struct {
	Name         string
	Address      net.IP
	MAC          net.HardwareAddr
	SSHConfig    *SSHConfig
	Capabilities MachineCapabilities
}

type Server struct {
	Host             net.IP
	Port             uint16
	Broadcast        net.IP
	Secret           string
	ARPInterfaceName *string
	TLSConfig        *TLSConfig
}

type OS string

const (
	OSLinux   OS = "linux"
	OSMacOS   OS = "macos"
	OSWindows OS = "windows"
)

func parseOS(value string) (OS, error) {
	switch strings.ToLower(value) {
	case "linux":
		return OSLinux, nil
	case "windows", "win":
		return OSWindows, nil
	case "macos", "mac":
		return OSMacOS, nil
	default:
		return "", fmt.Errorf("unsupported OS: %q", value)
	}
}
