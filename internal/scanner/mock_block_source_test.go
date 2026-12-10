package scanner

import (
	"context"
	"errors"
	"math/big"

	"github.com/ethereum/go-ethereum/core/types"
)

type MockBlockSource struct {
	LatestBlock uint64
	Blocks      map[uint64]*types.Block

	Err error

	LatestBlockErr error
	GetBlockErr    error

	LatestBlockFailuresRemaining int
	GetBlockFailuresRemaining    int

	LatestBlockCalls int
	GetBlockCalls    int
}

func (m *MockBlockSource) GetLatestBlockNumber(
	ctx context.Context,
) (uint64, error) {
	m.LatestBlockCalls++

	if err := ctx.Err(); err != nil {
		return 0, err
	}

	if m.LatestBlockFailuresRemaining > 0 {
		m.LatestBlockFailuresRemaining--

		err := m.LatestBlockErr
		if err == nil {
			err = errors.New("temporary latest block error")
		}

		return 0, err
	}

	if m.Err != nil {
		return 0, m.Err
	}

	return m.LatestBlock, nil
}

func (m *MockBlockSource) GetBlock(
	ctx context.Context,
	blockNumber uint64,
) (*types.Block, error) {
	m.GetBlockCalls++

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	if m.GetBlockFailuresRemaining > 0 {
		m.GetBlockFailuresRemaining--

		err := m.GetBlockErr
		if err == nil {
			err = errors.New("temporary get block error")
		}

		return nil, err
	}

	if m.Err != nil {
		return nil, m.Err
	}

	block, ok := m.Blocks[blockNumber]
	if !ok {
		return nil, nil
	}

	return block, nil
}

var _ BlockSource = (*MockBlockSource)(nil)

func newMockBlock(number uint64) *types.Block {
	header := &types.Header{
		Number: big.NewInt(int64(number)),
	}

	return types.NewBlockWithHeader(header)
}
