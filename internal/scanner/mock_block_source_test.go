package scanner

import (
	"context"
	"math/big"

	"github.com/ethereum/go-ethereum/core/types"
)

type MockBlockSource struct {
	LatestBlock uint64
	Blocks      map[uint64]*types.Block
	Err         error
}

func (m *MockBlockSource) GetLatestBlockNumber(
	ctx context.Context,
) (uint64, error) {
	if m.Err != nil {
		return 0, m.Err
	}

	return m.LatestBlock, nil
}

func (m *MockBlockSource) GetBlock(
	ctx context.Context,
	blockNumber uint64,
) (*types.Block, error) {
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
