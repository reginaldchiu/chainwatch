package main

import (
	"fmt"

	"github.com/ethereum/go-ethereum/common"
)

func main() {
	address := "0x52908400098527886E0F7030069857D2E4169EE7"

	if valid := common.IsHexAddress(address); valid {
		result := common.HexToAddress(address)

		fmt.Println("address:", result.Hex())
	} else {
		fmt.Println("Invalid address:", address)
	}
}
