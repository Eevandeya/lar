package config

type ClientConfig struct {
	Gateway Gateway
}

type Gateway struct {
	Address string
	Secret  string
}
