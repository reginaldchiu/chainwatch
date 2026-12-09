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

func TestGetBlock(t *testing.T) {
	expectedErr := errors.New("RPC connection failed")

	expectedBlock := types.NewBlockWithHeader(&types.Header{
		Number: big.NewInt(12345),
	})

	tests := []struct {
		name    string
		mock    *MockEthereumRPC
		wantErr error
		wantNum uint64
	}{
		{
			name: "success",
			mock: &MockEthereumRPC{
				Block: expectedBlock,
			},
			wantNum: 12345,
		},
		{
			name: "RPC error",
			mock: &MockEthereumRPC{
				Err: expectedErr,
			},
			wantErr: expectedErr,
		},
		{
			name: "nil block",
			mock: &MockEthereumRPC{
				Block: nil,
			},
			wantErr: ErrEmptyBlock,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &Client{
				client: tt.mock,
			}

			block, err := client.GetBlock(
				context.Background(),
				12345,
			)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if !errors.Is(err, tt.wantErr) {
					t.Errorf("expected error %v, got %v", tt.wantErr, err)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.wantErr == nil {
				if block == nil {
					t.Fatal("expected block, got nil")
				}

				if block.NumberU64() != tt.wantNum {
					t.Errorf("expected block number %d, got %d", tt.wantNum, block.NumberU64())
				}
			}

			if tt.mock.BlockCalls != 1 {
				t.Errorf("expected 1 BlockByNumber call, got %d", tt.mock.BlockCalls)
			}
		})
	}
}
