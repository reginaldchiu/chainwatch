package scanner

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
)

var (
	ErrInvalidScanInterval = errors.New("scan interval must be greater than zero")
	ErrInvalidScanTimeout  = errors.New("invalid scan timeout")
)

type BlockSource interface {
	GetLatestBlockNumber(ctx context.Context) (uint64, error)
	GetBlock(ctx context.Context, blockNumber uint64) (*types.Block, error)
}

type BlockProcessor interface {
	ProcessBlock(ctx context.Context, block *types.Block) error
}

type Scanner struct {
	source       BlockSource
	processor    BlockProcessor
	currentBlock uint64
	retryPolicy  RetryPolicy
}

func NewScanner(
	source BlockSource,
	processor BlockProcessor,
	startBlock uint64,
	retryPolicy RetryPolicy,
) (*Scanner, error) {
	if err := retryPolicy.Validate(); err != nil {
		return nil, fmt.Errorf("invalid retry policy: %w", err)
	}

	return &Scanner{
		source:       source,
		processor:    processor,
		currentBlock: startBlock,
		retryPolicy:  retryPolicy,
	}, nil
}

func (s *Scanner) ScanOnce(ctx context.Context) error {
	var latestBlock uint64

	err := Retry(ctx, s.retryPolicy, func(ctx context.Context) error {
		var err error
		latestBlock, err = s.source.GetLatestBlockNumber(ctx)
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to get latest block: %w", err)
	}

	if s.currentBlock >= latestBlock {
		return nil
	}

	nextBlock := s.currentBlock + 1

	var block *types.Block
	err = Retry(ctx, s.retryPolicy, func(ctx context.Context) error {
		var err error
		block, err = s.source.GetBlock(ctx, nextBlock)
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to get block %d: %w", nextBlock, err)
	}

	if block == nil {
		return fmt.Errorf("block %d is nil", nextBlock)
	}

	if err := s.processor.ProcessBlock(ctx, block); err != nil {
		return fmt.Errorf("failed to process block %d: %w", nextBlock, err)
	}

	s.currentBlock = nextBlock

	return nil
}

func (s *Scanner) CurrentBlock() uint64 {
	return s.currentBlock
}

func (s *Scanner) Scan(
	ctx context.Context,
	interval time.Duration,
	timeout time.Duration,
) error {
	if interval <= 0 {
		return ErrInvalidScanInterval
	}

	if timeout <= 0 {
		return ErrInvalidScanTimeout
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		scanCtx, cancel := context.WithTimeout(ctx, timeout)

		err := s.ScanOnce(scanCtx)
		cancel()

		if err != nil {
			return err
		}

		select {
		case <-ticker.C:
			// Continue scanning.

		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
