package repository

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type Transaction struct {
	ChainID           int64
	Hash              common.Hash
	BlockNumber       uint64
	From              common.Address
	To                *common.Address
	Value             *big.Int
	GasUsed           uint64
	EffectiveGasPrice *big.Int
	Status            uint64
}

type TransactionRepository interface {
	ProcessTransaction(
		ctx context.Context,
		transaction Transaction,
	) (bool, error)
}
