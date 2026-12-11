package repository

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/reginaldchiu/chainwatch/internal/scanner"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func TestNewPostgresCheckpointStore(t *testing.T) {
	tests := []struct {
		name    string
		db      *sql.DB
		chainID int64
		wantErr bool
	}{
		{
			name:    "valid store",
			db:      &sql.DB{},
			chainID: 11155111,
		},
		{
			name:    "nil database",
			db:      nil,
			chainID: 11155111,
			wantErr: true,
		},
		{
			name:    "zero chain ID",
			db:      &sql.DB{},
			chainID: 0,
			wantErr: true,
		},
		{
			name:    "negative chain ID",
			db:      &sql.DB{},
			chainID: -1,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, err := NewPostgresCheckpointStore(
				tt.db,
				tt.chainID,
			)

			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.wantErr {
				if store != nil {
					t.Fatal("expected nil store")
				}
				return
			}

			if store == nil {
				t.Fatal("expected non-nil store")
			}

			if store.chainID != tt.chainID {
				t.Errorf(
					"chainID = %d, want %d",
					store.chainID,
					tt.chainID,
				)
			}
		})
	}
}

func TestPostgresCheckpointStore(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL is not set; skipping PostgreSQL integration test")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("failed to ping database: %v", err)
	}

	const chainID1 int64 = 99155111
	const chainID2 int64 = 99155112

	cleanup := func(chainID int64) {
		_, err := db.Exec(
			`DELETE FROM scanner_checkpoints WHERE chain_id = $1`,
			chainID,
		)
		if err != nil {
			t.Errorf("failed to clean checkpoint: %v", err)
		}
	}

	cleanup(chainID1)
	cleanup(chainID2)

	t.Cleanup(func() {
		cleanup(chainID1)
		cleanup(chainID2)

		if err := db.Close(); err != nil {
			t.Errorf("failed to close database: %v", err)
		}
	})

	store, err := NewPostgresCheckpointStore(db, chainID1)
	if err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	t.Run("load nonexistent checkpoint", func(t *testing.T) {
		got, err := store.Load(ctx)
		if err != nil {
			t.Fatalf("Load returned error: %v", err)
		}

		if got != 0 {
			t.Errorf("Load = %d, want 0", got)
		}
	})

	t.Run("save initial checkpoint", func(t *testing.T) {
		err := store.Save(ctx, 100)
		if err != nil {
			t.Fatalf("Save returned error: %v", err)
		}

		got, err := store.Load(ctx)
		if err != nil {
			t.Fatalf("Load returned error: %v", err)
		}

		if got != 100 {
			t.Errorf("Load = %d, want 100", got)
		}
	})

	t.Run("save higher checkpoint", func(t *testing.T) {
		err := store.Save(ctx, 105)
		if err != nil {
			t.Fatalf("Save returned error: %v", err)
		}

		got, err := store.Load(ctx)
		if err != nil {
			t.Fatalf("Load returned error: %v", err)
		}

		if got != 105 {
			t.Errorf("Load = %d, want 105", got)
		}
	})

	t.Run("save same checkpoint", func(t *testing.T) {
		err := store.Save(ctx, 105)
		if err != nil {
			t.Fatalf("Save same checkpoint returned error: %v", err)
		}

		got, err := store.Load(ctx)
		if err != nil {
			t.Fatalf("Load returned error: %v", err)
		}

		if got != 105 {
			t.Errorf("Load = %d, want 105", got)
		}
	})

	t.Run("reject checkpoint regression", func(t *testing.T) {
		err := store.Save(ctx, 103)
		if !errors.Is(err, scanner.ErrCheckpointRegression) {
			t.Fatalf(
				"Save error = %v, want %v",
				err,
				scanner.ErrCheckpointRegression,
			)
		}

		got, err := store.Load(ctx)
		if err != nil {
			t.Fatalf("Load returned error: %v", err)
		}

		if got != 105 {
			t.Errorf("Load = %d, want 105", got)
		}
	})

	t.Run("different chains have independent checkpoints", func(t *testing.T) {
		otherStore, err := NewPostgresCheckpointStore(db, chainID2)
		if err != nil {
			t.Fatalf("failed to create second store: %v", err)
		}

		if err := otherStore.Save(ctx, 200); err != nil {
			t.Fatalf("Save returned error: %v", err)
		}

		got1, err := store.Load(ctx)
		if err != nil {
			t.Fatalf("Load first chain returned error: %v", err)
		}

		got2, err := otherStore.Load(ctx)
		if err != nil {
			t.Fatalf("Load second chain returned error: %v", err)
		}

		if got1 != 105 {
			t.Errorf("first chain checkpoint = %d, want 105", got1)
		}

		if got2 != 200 {
			t.Errorf("second chain checkpoint = %d, want 200", got2)
		}
	})

	t.Run("cancelled context", func(t *testing.T) {
		cancelledCtx, cancel := context.WithCancel(ctx)
		cancel()

		_, err := store.Load(cancelledCtx)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Load error = %v, want context.Canceled", err)
		}

		err = store.Save(cancelledCtx, 106)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Save error = %v, want context.Canceled", err)
		}
	})

	t.Run("block number exceeds BIGINT range", func(t *testing.T) {
		err := store.Save(ctx, uint64(math.MaxInt64)+1)
		if err == nil {
			t.Fatal("expected error for block number exceeding BIGINT range")
		}
	})
}

func TestPostgresCheckpointStoreConcurrentSave(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL is not set")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		t.Fatalf("failed to connect database: %v", err)
	}

	const chainID int64 = 99155113

	t.Cleanup(func() {
		_, err := db.Exec(
			`DELETE FROM scanner_checkpoints WHERE chain_id = $1`,
			chainID,
		)
		if err != nil {
			t.Errorf("failed to clean checkpoint: %v", err)
		}

		if err := db.Close(); err != nil {
			t.Errorf("failed to close database: %v", err)
		}
	})

	// 清理上次异常退出可能留下的数据。
	_, err = db.Exec(
		`DELETE FROM scanner_checkpoints WHERE chain_id = $1`,
		chainID,
	)
	if err != nil {
		t.Fatalf("failed to prepare test: %v", err)
	}

	store, err := NewPostgresCheckpointStore(db, chainID)
	if err != nil {
		t.Fatalf("failed to create checkpoint store: %v", err)
	}

	blockNumbers := []uint64{
		101, 105, 103, 110, 107,
	}

	var wg sync.WaitGroup
	errCh := make(chan error, len(blockNumbers))

	for _, blockNumber := range blockNumbers {
		wg.Add(1)

		go func(blockNumber uint64) {
			defer wg.Done()

			err := store.Save(ctx, blockNumber)
			if err != nil && !errors.Is(
				err,
				scanner.ErrCheckpointRegression,
			) {
				errCh <- err
			}
		}(blockNumber)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Errorf("unexpected concurrent save error: %v", err)
	}

	got, err := store.Load(ctx)
	if err != nil {
		t.Fatalf("failed to load checkpoint: %v", err)
	}

	const want uint64 = 110

	if got != want {
		t.Errorf("Load() = %d, want %d", got, want)
	}
}
