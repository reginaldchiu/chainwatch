package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
	"github.com/reginaldchiu/chainwatch/internal/config"
	"github.com/reginaldchiu/chainwatch/internal/ethereum"
)

func main() {
	cfg := config.Load()

	expectedChainID, err := config.ParseChainID(cfg.EthereumChainID)
	if err != nil {
		log.Fatal(err)
	}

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

	actualChainID, err := client.GetChainID(ctx)
	if err != nil {
		log.Printf("Failed to get Ethereum chain ID: %v", err)
		return
	}

	if err := ethereum.ValidateChainID(actualChainID, expectedChainID); err != nil {
		log.Printf("Ethereum network validation failed: %v", err)
		return
	}

	fmt.Println("Ethereum Chain ID:", actualChainID)
	fmt.Println("Ethereum network validation successful")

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

	// Parse transaction details
	fmt.Println("\n========== Transaction Details ==========")

	signer := types.LatestSignerForChainID(actualChainID)

	if limit > 3 {
		limit = 3
	}

	for i := 0; i < limit; i++ {
		tx := transactions[i]

		receipt, err := client.GetTransactionReceipt(ctx, tx.Hash())
		if err != nil {
			log.Println("Failed to get receipt:", err)
			continue
		}
		fmt.Println("Receipt Status:", receipt.Status)

		if receipt.Status == types.ReceiptStatusSuccessful {
			fmt.Println("Execution Result: Success")
		} else {
			fmt.Println("Execution Result: Failed")
		}

		fmt.Println("Gas Used:", receipt.GasUsed)
		fmt.Println("Effective Gas Price:", receipt.EffectiveGasPrice.String())

		fmt.Printf("\n----- Transaction %d -----\n", i+1)

		fmt.Println("Hash:", tx.Hash().Hex())

		from, err := types.Sender(signer, tx)
		if err != nil {
			log.Println("Failed to recover sender:", err)
			continue
		}

		fmt.Println("From:", from.Hex())

		to := tx.To()
		if to == nil {
			fmt.Println("To: Contract Creation")
		} else {
			fmt.Println("To:", to.Hex())
		}

		// Transaction Value
		fmt.Println("Value (Wei):", tx.Value().String())

		// Nonce
		fmt.Println("Nonce:", tx.Nonce())

		// Gas Limit
		fmt.Println("Gas Limit:", tx.Gas())

		// Transaction Type
		fmt.Println("Transaction Type:", tx.Type())

		// EIP-1599 fee inforamtion
		fmt.Println("Gas Fee Cap:", tx.GasFeeCap().String())
		fmt.Println("Gas Tip Cap:", tx.GasTipCap().String())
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
