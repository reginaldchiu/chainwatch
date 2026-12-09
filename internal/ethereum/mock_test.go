package ethereum

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type MockEthereumRPC struct {
	Header       *types.Header
	Balance      *big.Int
	Block        *types.Block
	Receipt      *types.Receipt
	Err          error
	ReceiptErr   error
	CallCount    int
	BalanceCalls int
	BlockCalls   int
}

func (m *MockEthereumRPC) HeaderByNumber(
	ctx context.Context,
	number *big.Int,
) (*types.Header, error) {
	m.CallCount++

	if m.Err != nil {
		return nil, m.Err
	}

	return m.Header, nil
}

func (m *MockEthereumRPC) BalanceAt(
	ctx context.Context,
	account common.Address,
	blockNumber *big.Int,
) (*big.Int, error) {
	m.BalanceCalls++

	if m.Err != nil {
		return nil, m.Err
	}

	return m.Balance, nil
}

func (m *MockEthereumRPC) BlockByNumber(
	ctx context.Context,
	number *big.Int,
) (*types.Block, error) {
	m.BlockCalls++

	if m.Err != nil {
		return nil, m.Err
	}

	return m.Block, nil
}

func (m *MockEthereumRPC) TransactionReceipt(
	ctx context.Context,
	txHash common.Hash,
) (*types.Receipt, error) {
	if m.Err != nil {
		return nil, m.Err
	}

	return m.Receipt, m.ReceiptErr
}

func (m *MockEthereumRPC) Close() {}
