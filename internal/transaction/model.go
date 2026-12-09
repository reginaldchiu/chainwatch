package transaction

import (
	"fmt"
	"math/big"
	"strings"
	"time"
)

type Transaction struct {
	Hash      string
	From      string
	To        string
	ValueWei  string
	BlockNum  uint64
	Timestamp time.Time
}

type ProcessResult struct {
	TxHash string
	Err    error
}

func (tx *Transaction) Validate() error {
	if strings.TrimSpace(tx.Hash) == "" {
		return fmt.Errorf("transaction hash cannot be empty")
	}

	if strings.TrimSpace(tx.From) == "" {
		return fmt.Errorf("transaction from address cannot be empty")
	}

	if strings.TrimSpace(tx.To) == "" {
		return fmt.Errorf("transaction to address cannot be empty")
	}

	value, ok := new(big.Int).SetString(tx.ValueWei, 10)
	if !ok {
		return fmt.Errorf("invalid transaction value: %s", tx.ValueWei)
	}

	if value.Sign() < 0 {
		return fmt.Errorf("transaction value cannot be negative")
	}

	if tx.BlockNum == 0 {
		return fmt.Errorf("block number must be greater than zero")
	}

	return nil
}
