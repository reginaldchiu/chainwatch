package scanner

import (
	"context"
	"errors"
	"testing"

	"github.com/ethereum/go-ethereum/core/types"
)

type MockBlockProcessor struct {
	Err             error
	ProcessedBlocks []uint64
}

func (m *MockBlockProcessor) ProcessBlock(
	ctx context.Context,
	block *types.Block,
) error {
	if m.Err != nil {
		return m.Err
	}

	m.ProcessedBlocks = append(m.ProcessedBlocks, block.NumberU64())

	return nil
}

var _ BlockProcessor = (*MockBlockProcessor)(nil)

func TestScanOnceSuccess(t *testing.T) {
	source := &MockBlockSource{
		LatestBlock: 103,
		Blocks: map[uint64]*types.Block{
			101: newMockBlock(101),
			102: newMockBlock(102),
			103: newMockBlock(103),
		},
	}

	processor := &MockBlockProcessor{}

	scanner := NewScanner(source, processor, 100)

	err := scanner.ScanOnce(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if got, want := scanner.CurrentBlock(), uint64(101); got != want {
		t.Errorf("CurrentBlock() = %d, want %d", got, want)
	}

	if len(processor.ProcessedBlocks) != 1 {
		t.Fatalf("ProcessedBlocks length = %d, want 1", len(processor.ProcessedBlocks))
	}

	if got, want := processor.ProcessedBlocks[0], uint64(101); got != want {
		t.Errorf("ProcessedBlocks[0] = %d, want %d", got, want)
	}
}

func TestScanOnceProcessFailure(t *testing.T) {
	expectedErr := errors.New("block processing failed")

	source := &MockBlockSource{
		LatestBlock: 103,
		Blocks: map[uint64]*types.Block{
			101: newMockBlock(101),
			102: newMockBlock(102),
			103: newMockBlock(103),
		},
	}

	processor := &MockBlockProcessor{
		Err: expectedErr,
	}

	scanner := NewScanner(source, processor, 100)
	err := scanner.ScanOnce(context.Background())

	if !errors.Is(err, expectedErr) {
		t.Errorf("expected error %v, got %v", expectedErr, err)
	}

	if got, want := scanner.CurrentBlock(), uint64(100); got != want {
		t.Errorf("CurrentBlock() = %d, want %d", got, want)
	}

	if len(processor.ProcessedBlocks) != 0 {
		t.Errorf("ProcessedBlocks length = %d, want 0", len(processor.ProcessedBlocks))
	}
}

func TestScanOnceNoNewBlock(t *testing.T) {
	source := &MockBlockSource{
		LatestBlock: 103,
		Blocks:      map[uint64]*types.Block{},
	}

	processor := &MockBlockProcessor{}

	scanner := NewScanner(source, processor, 103)

	err := scanner.ScanOnce(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if got, want := scanner.CurrentBlock(), uint64(103); got != want {
		t.Errorf("CurrentBlock() = %d, want %d", got, want)
	}

	if len(processor.ProcessedBlocks) != 0 {
		t.Errorf("ProcessedBlocks length = %d, want 0", len(processor.ProcessedBlocks))
	}
}
