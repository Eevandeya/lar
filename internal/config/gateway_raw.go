package config

type GatewayConfigRaw struct {
	Machines map[string]*MachineRaw `yaml:"machines"`
	Server   *ServerRaw             `yaml:"server"`
}

type SSHConfigRaw struct {
	User             *string `yaml:"user"`
	IdentityFilePath *string `yaml:"identity-file"`
	Port             *uint16 `yaml:"ssh-port"`
	OS               *string `yaml:"os"`
}

type MachineRaw struct {
	Address   IP            `yaml:"address"`
	MAC       MACAddr       `yaml:"mac"`
	SSHConfig *SSHConfigRaw `yaml:"ssh"`
}

type ServerRaw struct {
	Host             IP            `yaml:"host"`
	Port             *uint16       `yaml:"port"`
	Broadcast        IP            `yaml:"broadcast"`
	Secret           *string       `yaml:"secret"`
	ARPInterfaceName *string       `yaml:"arp-interface"`
	TLSConfig        *TLSConfigRaw `yaml:"tls"`
}

type TLSConfigRaw struct {
	CertificateFilePath *string `yaml:"cert-file"`
	KeyFilePath         *string `yaml:"key-file"`
}
