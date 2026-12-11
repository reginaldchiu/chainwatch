package scanner

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var ErrCheckpointRegression = errors.New("checkpoint cannot move backwards")

type CheckpointStore interface {
	Load(ctx context.Context) (uint64, error)
	Save(ctx context.Context, blockNumber uint64) error
}

type MemoryCheckpointStore struct {
	mu          sync.RWMutex
	blockNumber uint64
}

func NewMemoryCheckpointStore(initialBlock uint64) *MemoryCheckpointStore {
	return &MemoryCheckpointStore{
		blockNumber: initialBlock,
	}
}

func (m *MemoryCheckpointStore) Load(ctx context.Context) (uint64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	return m.blockNumber, nil
}

func (m *MemoryCheckpointStore) Save(ctx context.Context, blockNumber uint64) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if blockNumber < m.blockNumber {
		return fmt.Errorf(
			"%w: current=%d, requested=%d",
			ErrCheckpointRegression,
			m.blockNumber,
			blockNumber,
		)
	}

	m.blockNumber = blockNumber
	return nil
}
