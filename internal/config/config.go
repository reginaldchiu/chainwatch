package config

import (
	"errors"
	"fmt"
	"math/big"
	"os"
)

var ErrInvalidChainID = errors.New("invalid Ethereum chain ID")

type Config struct {
	EthereumRPCURL  string
	EthereumChainID string
}

func Load() Config {
	return Config{
		EthereumRPCURL:  os.Getenv("ETHEREUM_RPC_URL"),
		EthereumChainID: os.Getenv("ETHEREUM_CHAIN_ID"),
	}
}

func ParseChainID(value string) (*big.Int, error) {
	if value == "" {
		return nil, fmt.Errorf("%w: cannnot be empty", ErrInvalidChainID)
	}

	chainID, ok := new(big.Int).SetString(value, 10)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrInvalidChainID, value)
	}

	if chainID.Sign() <= 0 {
		return nil, fmt.Errorf("%w: must be positive", ErrInvalidChainID)
	}

	return chainID, nil
}
