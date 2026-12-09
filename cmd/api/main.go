package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"os"
	"time"

	"github.com/reginaldchiu/chainwatch/internal/config"
	"github.com/reginaldchiu/chainwatch/internal/ethereum"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	client, err := ethereum.NewClient(ctx, cfg.EthereumRPCURL)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	blockNumber, err := client.GetLatestBlockNumber(ctx)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Latest block:", blockNumber)

	address, err := ethereum.ParseAddress(
		"0x0000000000000000000000000000000000000001",
	)
	if err != nil {
		log.Fatal(err)
	}

	balance, err := client.GetBalance(ctx, address)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Wallet:", address.Hex())
	fmt.Println("Balance (Wei):", balance.String())

	weiPerETH := new(big.Int).Exp(
		big.NewInt(10),
		big.NewInt(18),
		nil,
	)

	ethBalance := new(big.Rat).SetFrac(balance, weiPerETH)

	fmt.Println("Balance (ETH):", ethBalance.FloatString(18))

	_ = os.Getenv("ETHREUM_RPC_URL")
}
