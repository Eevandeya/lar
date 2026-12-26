package config

type ClientConfigRaw struct {
	Gateway *GatewayRaw `yaml:"gateway"`
}

type GatewayRaw struct {
	Address *string `yaml:"address"`
	Secret  *string `yaml:"secret"`
}
