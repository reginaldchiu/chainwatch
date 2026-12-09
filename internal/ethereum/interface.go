package ethereum

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type EthereumRPC interface {
	HeaderByNumber(
		ctx context.Context,
		number *big.Int,
	) (*types.Header, error)

	BalanceAt(
		ctx context.Context,
		account common.Address,
		blockNumber *big.Int,
	) (*big.Int, error)

	BlockByNumber(
		ctx context.Context,
		number *big.Int,
	) (*types.Block, error)

	TransactionReceipt(
		ctx context.Context,
		txHash common.Hash,
	) (*types.Receipt, error)

	ChainID(ctx context.Context) (*big.Int, error)

	Close()
}
