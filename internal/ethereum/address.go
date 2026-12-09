package ethereum

import (
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/common"
)

func ParseAddress(address string) (common.Address, error) {
	if !common.IsHexAddress(address) {
		return common.Address{}, fmt.Errorf("invalid Etherum address: %s", address)
	}

	parsed := common.HexToAddress(address)

	hasLower := strings.ContainsAny(address[2:], "abcdef")
	hasUpper := strings.ContainsAny(address[2:], "ABCDEF")

	if hasLower && hasUpper && address != parsed.Hex() {
		return common.Address{}, fmt.Errorf("invalid Ethereum address checksum: %s", address)
	}

	return common.HexToAddress(address), nil
}
