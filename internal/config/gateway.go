package config

import "net"

type GatewayConfig struct {
	Machines map[string]*Machine
	Server   Server
}

type SSHConfig struct {
	User             string
	IdentityFilePath string
	Port             uint16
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
