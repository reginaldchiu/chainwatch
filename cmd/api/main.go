package main

import (
	"context"
	"fmt"
	"log"

	"github.com/reginaldchiu/chainwatch/internal/config"
	"github.com/reginaldchiu/chainwatch/internal/ethereum"
	"github.com/reginaldchiu/chainwatch/internal/transaction"
)

func main() {
	cfg := config.Load()
	fmt.Println("Ethereum RPC URL:", cfg.EthereumRPCURL)

	ctx := context.Background()

	ethClient, err := ethereum.NewClient(ctx, cfg.EthereumRPCURL)
	if err != nil {
		log.Fatalf("Failed to connect Ethereum RPC: %v", err)
	}
	defer ethClient.Close()

	blockNumber, err := ethClient.GetLatestBlockNumber(ctx)
	if err != nil {
		log.Fatalf("Failed to get latest block number: %v", err)
	}

	fmt.Printf("Latest Ethereum block: %d\n", blockNumber)

	processor := transaction.NewDefaultTransactionProcessor()

	const workerNum = 3

	pool := transaction.NewWorkerPool(processor, workerNum)

	jobs := make(chan transaction.Transaction, 5)
	results := make(chan transaction.ProcessResult, 5)

	transactions := []transaction.Transaction{
		{
			Hash:     "0xabc001",
			From:     "0x111",
			To:       "0x222",
			ValueWei: "100",
			BlockNum: 1001,
		},
		{
			Hash:     "0xabc002",
			From:     "0x333",
			To:       "0x444",
			ValueWei: "200",
			BlockNum: 1002,
		},
		{
			Hash:     "0xabc003",
			From:     "0x555",
			To:       "0x666",
			ValueWei: "abc",
			BlockNum: 1003,
		},
		{
			Hash:     "0xabc004",
			From:     "0x777",
			To:       "0x888",
			ValueWei: "400",
			BlockNum: 1004,
		},
		{
			Hash:     "0xabc005",
			From:     "0x999",
			To:       "0xaaa",
			ValueWei: "500",
			BlockNum: 1005,
		},
	}

	for _, tx := range transactions {
		jobs <- tx
	}

	close(jobs)

	go pool.Run(ctx, jobs, results)

	for result := range results {
		if result.Err != nil {
			fmt.Printf("Transaction %s failed: %v\n", result.TxHash, result.Err)
		} else {
			fmt.Printf("Transaction %s processed successfully\n", result.TxHash)
		}
	}
}
