package scanner

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func TestNewMemoryCheckpointStore(t *testing.T) {
	store := NewMemoryCheckpointStore(100)

	got, err := store.Load(context.Background())
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got != 100 {
		t.Errorf("Load() = %d, want 100", got)
	}
}

func TestMemoryCheckpointStoreSaveAndLoad(t *testing.T) {
	store := NewMemoryCheckpointStore(100)
	ctx := context.Background()

	err := store.Save(ctx, 101)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	got, err := store.Load(ctx)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got != 101 {
		t.Errorf("Load() = %d, want 101", got)
	}
}

func TestMemoryCheckpointStoreMultipleSaves(t *testing.T) {
	store := NewMemoryCheckpointStore(100)
	ctx := context.Background()

	blocks := []uint64{101, 102, 103}

	for _, block := range blocks {
		if err := store.Save(ctx, block); err != nil {
			t.Fatalf("Save(%d) error = %v", block, err)
		}
	}

	got, err := store.Load(ctx)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got != 103 {
		t.Errorf("Load() = %d, want 103", got)
	}
}

func TestMemoryCheckpointStoreLoadCanceledContext(t *testing.T) {
	store := NewMemoryCheckpointStore(100)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := store.Load(ctx)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("Load() error = %v, want %v", err, context.Canceled)
	}
}

func TestMemoryCheckpointStoreSaveCanceledContext(t *testing.T) {
	store := NewMemoryCheckpointStore(100)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := store.Save(ctx, 101)

	if !errors.Is(err, context.Canceled) {
		t.Errorf("Save() error = %v, want %v", err, context.Canceled)
	}

	got, err := store.Load(context.Background())
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got != 100 {
		t.Errorf("Load() = %d, want 100", got)
	}
}

func TestMemoryCheckpointStoreConcurrentAccess(t *testing.T) {
	store := NewMemoryCheckpointStore(0)
	ctx := context.Background()

	const goroutines = 10
	const operations = 100

	var wg sync.WaitGroup

	for i := 0; i < goroutines; i++ {
		wg.Add(1)

		go func(id int) {
			defer wg.Done()

			for j := 0; j < operations; j++ {
				block := uint64(id*operations + j)

				err := store.Save(ctx, block)
				if err != nil && !errors.Is(err, ErrCheckpointRegression) {
					t.Errorf("Save() error = %v", err)
					return
				}

				if _, err := store.Load(ctx); err != nil {
					t.Errorf("Load() error = %v", err)
					return
				}
			}
		}(i)
	}

	wg.Wait()

	got, err := store.Load(ctx)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got != 999 {
		t.Errorf("Load() = %d, want 999", got)
	}
}

func TestMemoryCheckpointStoreRejectsRegression(t *testing.T) {
	store := NewMemoryCheckpointStore(105)
	ctx := context.Background()

	err := store.Save(ctx, 103)

	if !errors.Is(err, ErrCheckpointRegression) {
		t.Fatalf("Save() error = %v, want %v", err, ErrCheckpointRegression)
	}

	got, err := store.Load(ctx)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if got != 105 {
		t.Errorf("Load() = %d, want 105", got)
	}
}

func TestMemoryCheckPointStoreAllowsSameBlock(t *testing.T) {
	store := NewMemoryCheckpointStore(105)

	err := store.Save(context.Background(), 105)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
}
