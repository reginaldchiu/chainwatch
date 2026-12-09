package ethereum

import (
	"errors"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/common"
)

func ParseAddress(address string) (common.Address, error) {
	if !strings.HasPrefix(address, "0x") {
		return common.Address{}, errors.New("Ethereum address must start with 0x")
	}

	if !common.IsHexAddress(address) {
		return common.Address{}, fmt.Errorf("invalid Ethereum address: %s", address)
	}

	parsed := common.HexToAddress(address)

	hasLower := strings.ContainsAny(address[2:], "abcdef")
	hasUpper := strings.ContainsAny(address[2:], "ABCDEF")

	if hasLower && hasUpper && address != parsed.Hex() {
		return common.Address{}, fmt.Errorf("invalid Ethereum address checksum: %s", address)
	}

	return common.HexToAddress(address), nil
}
