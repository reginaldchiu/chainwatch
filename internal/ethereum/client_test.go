package ethereum

import (
	"context"
	"errors"
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func TestGetLatestBlockNumber(t *testing.T) {
	expectedErr := errors.New("RPC connection failed")

	tests := []struct {
		name          string
		mock          *MockEthereumRPC
		expectedBlock uint64
		expectedErr   error
	}{
		{
			name: "success",
			mock: &MockEthereumRPC{
				Header: &types.Header{
					Number: big.NewInt(12345),
				},
			},
			expectedBlock: 12345,
			expectedErr:   nil,
		},
		{
			name: "RPC error",
			mock: &MockEthereumRPC{
				Err: expectedErr,
			},
			expectedBlock: 0,
			expectedErr:   expectedErr,
		},
		{
			name: "nil header",
			mock: &MockEthereumRPC{
				Header: nil,
			},
			expectedBlock: 0,
			expectedErr:   ErrEmptyHeader,
		},
		{
			name: "nil block number",
			mock: &MockEthereumRPC{
				Header: &types.Header{
					Number: nil,
				},
			},
			expectedBlock: 0,
			expectedErr:   ErrEmptyBlockNumber,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &Client{
				client: tt.mock,
			}

			blockNumber, err := client.GetLatestBlockNumber(
				context.Background(),
			)

			if tt.expectedErr == nil {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
			} else {
				if !errors.Is(err, tt.expectedErr) {
					t.Fatalf("expected error %v, got %v", tt.expectedErr, err)
				}
			}

			if blockNumber != tt.expectedBlock {
				t.Errorf("expected block %d, got %d", tt.expectedBlock, blockNumber)
			}

			if tt.mock.CallCount != 1 {
				t.Errorf("expected 1 RPC call, got %d", tt.mock.CallCount)
			}
		})
	}
}

func TestGetBalance(t *testing.T) {
	expectedBalance := big.NewInt(1000000000000000000)

	mock := &MockEthereumRPC{
		Balance: expectedBalance,
	}

	client := &Client{
		client: mock,
	}

	address := common.HexToAddress("0x0000000000000000000000000000000000000001")

	balance, err := client.GetBalance(
		context.Background(),
		address,
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if balance.Cmp(expectedBalance) != 0 {
		t.Errorf("expected balance %s, got %s", expectedBalance, balance)
	}

	if mock.BalanceCalls != 1 {
		t.Errorf("expected 1 BalanceAt call, got %d", mock.BalanceCalls)
	}
}
