package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"

	"github.com/reginaldchiu/chainwatch/internal/scanner"
)

var (
	ErrInvalidChainID = errors.New("invalid chain ID")
	ErrEmptyDatabase  = errors.New("database is nil")
)

type PostgresCheckpointStore struct {
	db      *sql.DB
	chainID int64
}

func NewPostgresCheckpointStore(
	db *sql.DB,
	chainID int64,
) (*PostgresCheckpointStore, error) {
	if db == nil {
		return nil, ErrEmptyDatabase
	}

	if chainID <= 0 {
		return nil, ErrInvalidChainID
	}

	return &PostgresCheckpointStore{
		db:      db,
		chainID: chainID,
	}, nil
}

func (s *PostgresCheckpointStore) Load(
	ctx context.Context,
) (uint64, error) {
	const query = `
		SELECT block_number
		FROM scanner_checkpoints
		WHERE chain_id = $1
		`

	var blockNumber int64

	err := s.db.QueryRowContext(
		ctx,
		query,
		s.chainID,
	).Scan(&blockNumber)

	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}

	if err != nil {
		return 0, fmt.Errorf("failed to load checkpoint: %w", err)
	}

	return uint64(blockNumber), nil
}

func (s *PostgresCheckpointStore) Save(
	ctx context.Context,
	blockNumber uint64,
) error {
	if blockNumber > math.MaxInt64 {
		return fmt.Errorf("block number %d exceeds PostgreSQL BIGINT range", blockNumber)
	}

	const query = `
		INSERT INTO scanner_checkpoints (
			chain_id,
			block_number
		)
		VALUES ($1, $2)
		ON CONFLICT (chain_id)
		DO UPDATE SET
			block_number = EXCLUDED.block_number,
			updated_at = now()
		WHERE
			scanner_checkpoints.block_number <= EXCLUDED.block_number
		`

	result, err := s.db.ExecContext(
		ctx,
		query,
		s.chainID,
		int64(blockNumber),
	)
	if err != nil {
		return fmt.Errorf("failed to save checkpoint: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if rowsAffected == 0 {
		return scanner.ErrCheckpointRegression
	}

	return nil
}
