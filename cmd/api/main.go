package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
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

	block, err := client.GetBlock(ctx, blockNumber)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("\n========== Block Information ==========")
	fmt.Println("Block Number:", block.NumberU64())
	fmt.Println("Block Hash:", block.Hash().Hex())
	fmt.Println("Parent Hash:", block.ParentHash().Hex())

	blockTime := time.Unix(
		int64(block.Time()),
		0,
	).UTC()

	fmt.Println("Timestamp:", block.Time())
	fmt.Println("Block Time:", blockTime.Format(time.RFC3339))

	transactions := block.Transactions()

	fmt.Println("Transaction Count:", len(transactions))
	fmt.Println("\nTransaction Hashes:")

	limit := len(transactions)
	if limit > 10 {
		limit = 10
	}

	for i := 0; i < limit; i++ {
		tx := transactions[i]
		fmt.Printf("Transaction %d: %s\n", i+1, tx.Hash().Hex())
	}

	if len(transactions) > limit {
		fmt.Printf("... add %d more transactions\n", len(transactions)-limit)
	}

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
}
