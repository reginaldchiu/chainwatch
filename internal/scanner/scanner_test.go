package scanner

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/core/types"
)

type MockBlockProcessor struct {
	Err               error
	ProcessedBlocks   []uint64
	ProcessBlockCalls int
}

func (m *MockBlockProcessor) ProcessBlock(
	ctx context.Context,
	block *types.Block,
) error {
	m.ProcessBlockCalls++

	if m.Err != nil {
		return m.Err
	}

	m.ProcessedBlocks = append(m.ProcessedBlocks, block.NumberU64())

	return nil
}

var _ BlockProcessor = (*MockBlockProcessor)(nil)

type signalingBlockSource struct {
	*MockBlockSource
	started chan struct{}
}

func (s *signalingBlockSource) GetLatestBlockNumber(ctx context.Context) (uint64, error) {
	select {
	case s.started <- struct{}{}:
	default:
	}

	return s.MockBlockSource.GetLatestBlockNumber(ctx)
}

var _ BlockSource = (*signalingBlockSource)(nil)

type CancelingBlockProcessor struct {
	ProcessedBlocks []uint64
	Cancel          context.CancelFunc
	CancelAfter     int
}

func (p *CancelingBlockProcessor) ProcessBlock(
	ctx context.Context,
	block *types.Block,
) error {
	p.ProcessedBlocks = append(p.ProcessedBlocks, uint64(block.NumberU64()))

	if len(p.ProcessedBlocks) >= p.CancelAfter {
		p.Cancel()
	}

	return nil
}

var _ BlockProcessor = (*CancelingBlockProcessor)(nil)

type TimeoutBlockProcessor struct{}

func (p *TimeoutBlockProcessor) ProcessBlock(
	ctx context.Context,
	block *types.Block,
) error {
	<-ctx.Done()
	return ctx.Err()
}

var _ BlockProcessor = (*TimeoutBlockProcessor)(nil)

func newTestScanner(
	t *testing.T,
	source BlockSource,
	processor BlockProcessor,
	startBlock uint64,
) *Scanner {
	t.Helper()

	checkpoint := NewMemoryCheckpointStore(startBlock)

	policy := RetryPolicy{
		MaxRetries:   3,
		InitialDelay: time.Millisecond,
		MaxDelay:     10 * time.Millisecond,
	}

	ctx := context.Background()

	scanner, err := NewScanner(ctx, source, processor, checkpoint, policy)
	if err != nil {
		t.Fatalf("failed to create scanner: %v", err)
	}

	return scanner
}

type FailOnceCheckpointStore struct {
	BlockNumber uint64
	SaveCalls   int
}

func (m *FailOnceCheckpointStore) Load(ctx context.Context) (uint64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	return m.BlockNumber, nil
}

func (m *FailOnceCheckpointStore) Save(ctx context.Context, blockNumber uint64) error {
	m.SaveCalls++

	if err := ctx.Err(); err != nil {
		return err
	}

	if m.SaveCalls == 1 {
		return errors.New("simulated checkpoint save failure")
	}

	m.BlockNumber = blockNumber
	return nil
}

type CheckpointTestProcessor struct {
	ProcessedBlocks []uint64
}

func (p *CheckpointTestProcessor) ProcessBlock(
	ctx context.Context,
	block *types.Block,
) error {
	p.ProcessedBlocks = append(p.ProcessedBlocks, block.NumberU64())

	return nil
}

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

	scanner := newTestScanner(t, source, processor, 100)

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

	scanner := newTestScanner(t, source, processor, 100)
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

	scanner := newTestScanner(t, source, processor, 103)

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

func TestScanInvalidInterval(t *testing.T) {
	tests := []struct {
		name     string
		interval time.Duration
	}{
		{
			name:     "zero interval",
			interval: 0,
		},
		{
			name:     "negative interval",
			interval: -time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := &MockBlockSource{}
			processor := &MockBlockProcessor{}

			scanner := newTestScanner(t, source, processor, 100)

			err := scanner.Scan(context.Background(), tt.interval, 50*time.Millisecond)

			if !errors.Is(err, ErrInvalidScanInterval) {
				t.Fatalf("expected ErrInvalidScanInterval, got %v", err)
			}
		})
	}
}

func TestScanContextAlreadyCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	source := &MockBlockSource{}
	processor := &MockBlockProcessor{}

	scanner := newTestScanner(t, source, processor, 100)

	err := scanner.Scan(ctx, time.Millisecond, 50*time.Millisecond)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if len(processor.ProcessedBlocks) != 0 {
		t.Errorf("ProcessedBlocks length = %d, want 0", len(processor.ProcessedBlocks))
	}
}

func TestScanCancelDuringExecution(t *testing.T) {
	baseSource := &MockBlockSource{
		LatestBlock: 100,
	}

	source := &signalingBlockSource{
		MockBlockSource: baseSource,
		started:         make(chan struct{}, 1),
	}

	processor := &MockBlockProcessor{}

	scanner := newTestScanner(t, source, processor, 100)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)

	go func() {
		done <- scanner.Scan(ctx, time.Millisecond, 50*time.Millisecond)
	}()

	select {
	case <-source.started:
		cancel()

	case <-time.After(time.Second):
		t.Fatal("scanner did not start")
	}

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("scanner did not stop after context cancellation")
	}

	if len(processor.ProcessedBlocks) != 0 {
		t.Errorf("ProcessedBlocks length = %d, want 0", len(processor.ProcessedBlocks))
	}
}

func TestScanProcessorError(t *testing.T) {
	expectedErr := errors.New("block processing failed")

	source := &MockBlockSource{
		LatestBlock: 101,
		Blocks: map[uint64]*types.Block{
			101: newMockBlock(101),
		},
	}

	processor := &MockBlockProcessor{
		Err: expectedErr,
	}

	scanner := newTestScanner(t, source, processor, 100)
	err := scanner.Scan(context.Background(), time.Millisecond, 50*time.Millisecond)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}

	if got, want := scanner.CurrentBlock(), uint64(100); got != want {
		t.Errorf("CurrentBlock() = %d, want %d", got, want)
	}

	if len(processor.ProcessedBlocks) != 0 {
		t.Errorf("ProcessedBlocks length = %d, want 0", len(processor.ProcessedBlocks))
	}
}

func TestScanContinuous(t *testing.T) {
	source := &MockBlockSource{
		LatestBlock: 103,
		Blocks: map[uint64]*types.Block{
			101: newMockBlock(101),
			102: newMockBlock(102),
			103: newMockBlock(103),
		},
	}

	ctx, cancel := context.WithCancel(context.Background())

	processor := &CancelingBlockProcessor{
		Cancel:      cancel,
		CancelAfter: 3,
	}

	scanner := newTestScanner(t, source, processor, 100)
	err := scanner.Scan(ctx, 10*time.Millisecond, time.Second)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if got, want := len(processor.ProcessedBlocks), 3; got != want {
		t.Fatalf("ProcessedBlocks length = %d, want %d", got, want)
	}

	expectedBlocks := []uint64{101, 102, 103}

	for i, want := range expectedBlocks {
		if got := processor.ProcessedBlocks[i]; got != want {
			t.Errorf("ProcessedBlocks[%d] = %d, want %d", i, got, want)
		}
	}

	if got, want := scanner.CurrentBlock(), uint64(102); got != want {
		t.Errorf("CurrentBlock() = %d, want %d", got, want)
	}
}

func TestScanTimeout(t *testing.T) {
	source := &MockBlockSource{
		LatestBlock: 101,
		Blocks: map[uint64]*types.Block{
			101: newMockBlock(101),
		},
	}

	processor := &TimeoutBlockProcessor{}

	scanner := newTestScanner(t, source, processor, 100)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	err := scanner.Scan(ctx, time.Millisecond, 50*time.Millisecond)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}

	if got, want := scanner.CurrentBlock(), uint64(100); got != want {
		t.Errorf("CurrentBlock() = %d, want %d", got, want)
	}
}

func TestScanInvalidTimeout(t *testing.T) {
	tests := []struct {
		name    string
		timeout time.Duration
	}{
		{
			name:    "zero timeout",
			timeout: 0,
		},
		{
			name:    "negative timeout",
			timeout: -1 * time.Second,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := &MockBlockSource{
				LatestBlock: 101,
				Blocks: map[uint64]*types.Block{
					101: newMockBlock(101),
				},
			}

			processor := &MockBlockProcessor{}
			scanner := newTestScanner(t, source, processor, 100)

			err := scanner.Scan(
				context.Background(),
				time.Second,
				tt.timeout,
			)

			if !errors.Is(err, ErrInvalidScanTimeout) {
				t.Fatalf("expected ErrInvalidScanTimeout, got, %v", err)
			}

			if got, want := scanner.CurrentBlock(), uint64(100); got != want {
				t.Errorf("CurrentBlock() = %d, want %d", got, want)
			}
		})
	}
}

func TestNewScanner(t *testing.T) {
	source := &MockBlockSource{}
	processor := &MockBlockProcessor{}

	tests := []struct {
		name        string
		retryPolicy RetryPolicy
		wantErr     bool
	}{
		{
			name: "valid retry policy",
			retryPolicy: RetryPolicy{
				MaxRetries:   3,
				InitialDelay: time.Second,
				MaxDelay:     5 * time.Second,
			},
			wantErr: false,
		},
		{
			name: "negative max retries",
			retryPolicy: RetryPolicy{
				MaxRetries:   -1,
				InitialDelay: time.Second,
				MaxDelay:     5 * time.Second,
			},
			wantErr: true,
		},
		{
			name: "zero initial delay",
			retryPolicy: RetryPolicy{
				MaxRetries:   3,
				InitialDelay: 0,
				MaxDelay:     5 * time.Second,
			},
			wantErr: true,
		},
		{
			name: "max delay smaller than initial delay",
			retryPolicy: RetryPolicy{
				MaxRetries:   3,
				InitialDelay: 5 * time.Second,
				MaxDelay:     time.Second,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			checkpoint := NewMemoryCheckpointStore(101)

			scanner, err := NewScanner(
				context.Background(),
				source,
				processor,
				checkpoint,
				tt.retryPolicy,
			)

			if tt.wantErr {
				if !errors.Is(err, ErrInvalidRetryPolicy) {
					t.Fatalf("expected ErrInvalidRetryPolicy, got %v", err)
				}

				if scanner != nil {
					t.Fatal("expected nil scanner, got non-nil")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if scanner == nil {
				t.Fatal("expected scanner, got nil")
			}

			if got, want := scanner.CurrentBlock(), uint64(101); got != want {
				t.Errorf("CurrentBlock() = %d, want %d", got, want)
			}

			if scanner.retryPolicy != tt.retryPolicy {
				t.Errorf("retryPolicy = %+v, want %+v", scanner.retryPolicy, tt.retryPolicy)
			}
		})
	}
}

func TestScanOnceRetryGetLatestBlockNumber(t *testing.T) {
	source := &MockBlockSource{
		LatestBlock: 101,
		Blocks: map[uint64]*types.Block{
			101: newMockBlock(101),
		},
		LatestBlockFailuresRemaining: 1,
		LatestBlockErr:               errors.New("temporary error"),
	}

	processor := &MockBlockProcessor{}
	scanner := newTestScanner(t, source, processor, 100)

	err := scanner.ScanOnce(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if got, want := source.LatestBlockCalls, 2; got != want {
		t.Errorf("LatestBlockCalls = %d, want %d", got, want)
	}

	if got, want := source.GetBlockCalls, 1; got != want {
		t.Errorf("GetBlockCalls = %d, want %d", got, want)
	}

	if got, want := processor.ProcessBlockCalls, 1; got != want {
		t.Errorf("ProcessBlockCalls = %d, want %d", got, want)
	}

	if got, want := scanner.CurrentBlock(), uint64(101); got != want {
		t.Errorf("CurrentBlock() = %d, want %d", got, want)
	}
}

func TestScanOnceRetryGetBlock(t *testing.T) {
	source := &MockBlockSource{
		LatestBlock: 101,
		Blocks: map[uint64]*types.Block{
			101: newMockBlock(101),
		},
		GetBlockFailuresRemaining: 2,
		GetBlockErr:               errors.New("temporary error"),
	}

	processor := &MockBlockProcessor{}
	scanner := newTestScanner(t, source, processor, 100)

	err := scanner.ScanOnce(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if got, want := source.LatestBlockCalls, 1; got != want {
		t.Errorf("LatestBlockCalls = %d, want %d", got, want)
	}

	if got, want := source.GetBlockCalls, 3; got != want {
		t.Errorf("GetBlockCalls = %d, want %d", got, want)
	}

	if got, want := processor.ProcessBlockCalls, 1; got != want {
		t.Errorf("ProcessBlockCalls = %d, want %d", got, want)
	}

	if got, want := scanner.CurrentBlock(), uint64(101); got != want {
		t.Errorf("CurrentBlock() = %d, want %d", got, want)
	}
}

func TestScanOnceRetryLatestBlockExhausted(t *testing.T) {
	expectedErr := errors.New("RPC unavailable")

	source := &MockBlockSource{
		LatestBlockFailuresRemaining: 10,
		LatestBlockErr:               expectedErr,
	}

	processor := &MockBlockProcessor{}
	scanner := newTestScanner(t, source, processor, 100)

	err := scanner.ScanOnce(context.Background())

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}

	if got, want := source.LatestBlockCalls, 4; got != want {
		t.Errorf("LatestBlockCalls = %d, want %d", got, want)
	}

	if got, want := source.GetBlockCalls, 0; got != want {
		t.Errorf("GetBlockCalls = %d, want %d", got, want)
	}

	if got, want := processor.ProcessBlockCalls, 0; got != want {
		t.Errorf("ProcessBlockCalls = %d, want %d", got, want)
	}

	if got, want := scanner.CurrentBlock(), uint64(100); got != want {
		t.Errorf("CurrentBlock() = %d, want %d", got, want)
	}
}

func TestScanOnceRetryGetBlockExhausted(t *testing.T) {
	expectedErr := errors.New("RPC unavailable")

	source := &MockBlockSource{
		LatestBlock:               101,
		GetBlockFailuresRemaining: 10,
		GetBlockErr:               expectedErr,
	}

	processor := &MockBlockProcessor{}
	scanner := newTestScanner(t, source, processor, 100)

	err := scanner.ScanOnce(context.Background())

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}

	if got, want := source.LatestBlockCalls, 1; got != want {
		t.Errorf("LatestBlockCalls = %d, want %d", got, want)
	}

	if got, want := source.GetBlockCalls, 4; got != want {
		t.Errorf("GetBlockCalls = %d, want %d", got, want)
	}

	if got, want := processor.ProcessBlockCalls, 0; got != want {
		t.Errorf("ProcessBlockCalls = %d, want %d", got, want)
	}

	if got, want := scanner.CurrentBlock(), uint64(100); got != want {
		t.Errorf("CurrentBlock() = %d, want %d", got, want)
	}
}

func TestScanOnceProcessFailureDoesNotRetry(t *testing.T) {
	expectedErr := errors.New("block processing failed")

	source := &MockBlockSource{
		LatestBlock: 101,
		Blocks: map[uint64]*types.Block{
			101: newMockBlock(101),
		},
	}

	processor := &MockBlockProcessor{
		Err: expectedErr,
	}
	scanner := newTestScanner(t, source, processor, 100)

	err := scanner.ScanOnce(context.Background())

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}

	if got, want := source.LatestBlockCalls, 1; got != want {
		t.Errorf("LatestBlockCalls = %d, want %d", got, want)
	}

	if got, want := source.GetBlockCalls, 1; got != want {
		t.Errorf("GetBlockCalls = %d, want %d", got, want)
	}

	if got, want := processor.ProcessBlockCalls, 1; got != want {
		t.Errorf("ProcessBlockCalls = %d, want %d", got, want)
	}

	if got, want := scanner.CurrentBlock(), uint64(100); got != want {
		t.Errorf("CurrentBlock() = %d, want %d", got, want)
	}
}

func TestScanOnceRetryCanceDuringWait(t *testing.T) {
	rpcErr := errors.New("rpc connection failed")

	source := &MockBlockSource{
		Err: rpcErr,
	}

	processor := &MockBlockProcessor{}

	policy := RetryPolicy{
		MaxRetries:   3,
		InitialDelay: time.Second,
		MaxDelay:     2 * time.Second,
	}

	checkpoint := NewMemoryCheckpointStore(100)
	scanner, err := NewScanner(
		context.Background(),
		source,
		processor,
		checkpoint,
		policy,
	)
	if err != nil {
		t.Fatalf("failed to create scanner: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	time.AfterFunc(20*time.Millisecond, cancel)

	err = scanner.ScanOnce(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	if got, want := source.LatestBlockCalls, 1; got != want {
		t.Errorf("LatestBlockCalls = %d, want %d", got, want)
	}

	if got, want := source.GetBlockCalls, 0; got != want {
		t.Errorf("GetBlockCalls = %d, want %d", got, want)
	}

	if got, want := scanner.CurrentBlock(), uint64(100); got != want {
		t.Errorf("CurrentBlock() = %d, want %d", got, want)
	}
}

func TestScanOnceCheckpointSaveFailure(t *testing.T) {
	ctx := context.Background()

	source := &MockBlockSource{
		LatestBlock: 101,
		Blocks: map[uint64]*types.Block{
			101: newMockBlock(101),
		},
	}

	processor := &CheckpointTestProcessor{}

	checkpoint := &FailOnceCheckpointStore{
		BlockNumber: 100,
	}

	policy := RetryPolicy{
		MaxRetries:   3,
		InitialDelay: time.Millisecond,
		MaxDelay:     10 * time.Millisecond,
	}

	scanner, err := NewScanner(
		ctx,
		source,
		processor,
		checkpoint,
		policy,
	)
	if err != nil {
		t.Fatalf("NewScanner() error = %v", err)
	}

	err = scanner.ScanOnce(ctx)
	if err == nil {
		t.Fatal("ScanOnce() expected error, got nil")
	}

	if got, want := scanner.CurrentBlock(), uint64(100); got != want {
		t.Fatalf("CurrentBlock() = %d, want %d", got, want)
	}

	if got, want := checkpoint.BlockNumber, uint64(100); got != want {
		t.Fatalf("Checkpoint = %d, want %d", got, want)
	}

	err = scanner.ScanOnce(ctx)
	if err != nil {
		t.Fatalf("ScanOnce() unexpected error = %v", err)
	}

	if got, want := scanner.CurrentBlock(), uint64(101); got != want {
		t.Fatalf("CurrentBlock() = %d, want %d", got, want)
	}

	if got, want := checkpoint.BlockNumber, uint64(101); got != want {
		t.Fatalf("Checkpoint = %d, want %d", got, want)
	}

	expected := []uint64{101, 101}

	if !reflect.DeepEqual(processor.ProcessedBlocks, expected) {
		t.Fatalf("ProcessedBlocks = %v, want %v", processor.ProcessedBlocks, expected)
	}

	if got, want := checkpoint.SaveCalls, 2; got != want {
		t.Fatalf("SaveCalls = %d, want %d", got, want)
	}
}
