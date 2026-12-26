package config

type GatewayConfigRaw struct {
	Machines map[string]*MachineRaw `yaml:"machines"`
	Server   *ServerRaw             `yaml:"server"`
}

type SSHConfigRaw struct {
	User             *string `yaml:"user"`
	IdentityFilePath *string `yaml:"identity-file"`
	Port             *int    `yaml:"port"`
	OS               *string `yaml:"os"`
}

type MachineRaw struct {
	Address   *string       `yaml:"address"`
	MAC       *string       `yaml:"mac"`
	SSHConfig *SSHConfigRaw `yaml:"ssh"`
}

type ServerRaw struct {
	Host             *string       `yaml:"host"`
	Port             *int          `yaml:"port"`
	Broadcast        *string       `yaml:"broadcast"`
	Secret           *string       `yaml:"secret"`
	ARPInterfaceName *string       `yaml:"arp-interface"`
	TLSConfig        *TLSConfigRaw `yaml:"tls"`
}

type TLSConfigRaw struct {
	CertificateFilePath *string `yaml:"cert-file"`
	KeyFilePath         *string `yaml:"key-file"`
}
