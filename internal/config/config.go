package config

import "os"

type Config struct {
	EthereumRPCURL string
}

func Load() Config {
	return Config{
		EthereumRPCURL: os.Getenv("ETHEREUM_RPC_URL"),
	}
}
