package ethereum

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/core/types"
)

type MockEthereumRPC struct {
	Header    *types.Header
	Err       error
	CallCount int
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

func (m *MockEthereumRPC) Close() {}
