package ethereum

import (
	"context"
	"errors"
	"math/big"
	"strings"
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

func TestGetTransactionReceipt(t *testing.T) {
	expectedErr := errors.New("RPC connection failed")

	expectedReceipt := &types.Receipt{
		Status:            types.ReceiptStatusSuccessful,
		GasUsed:           21000,
		EffectiveGasPrice: big.NewInt(2000000000),
	}

	txHash := common.HexToHash(
		"0xe1eadb4f779a4446911ad3617b10f58a5728e110f684a906a222f9cb7af3e34e",
	)

	tests := []struct {
		name        string
		mock        *MockEthereumRPC
		wantReceipt *types.Receipt
		wantErr     error
	}{
		{
			name: "success",
			mock: &MockEthereumRPC{
				Receipt: expectedReceipt,
			},
			wantReceipt: expectedReceipt,
		},
		{
			name: "RPC error",
			mock: &MockEthereumRPC{
				Err: expectedErr,
			},
			wantErr: expectedErr,
		},
		{
			name: "receipt error",
			mock: &MockEthereumRPC{
				ReceiptErr: expectedErr,
			},
			wantErr: expectedErr,
		},
		{
			name: "nil receipt",
			mock: &MockEthereumRPC{
				Receipt: nil,
			},
			wantErr: ErrEmptyReceipt,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &Client{
				client: tt.mock,
			}

			receipt, err := client.GetTransactionReceipt(
				context.Background(),
				txHash,
			)

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if !errors.Is(err, tt.wantErr) &&
					!strings.Contains(err.Error(), tt.wantErr.Error()) {
					t.Errorf(
						"expected error containing %q, got %q",
						tt.wantErr,
						err,
					)
				}
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tt.wantReceipt != nil {
				if receipt == nil {
					t.Fatal("expected receipt, got nil")
				}

				if receipt.Status != tt.wantReceipt.Status {
					t.Errorf(
						"expected status %d, got %d",
						tt.wantReceipt.Status,
						receipt.Status,
					)
				}

				if receipt.GasUsed != tt.wantReceipt.GasUsed {
					t.Errorf(
						"expected gas used %d, got %d",
						tt.wantReceipt.GasUsed,
						receipt.GasUsed,
					)
				}

				if receipt.EffectiveGasPrice.Cmp(
					tt.wantReceipt.EffectiveGasPrice,
				) != 0 {
					t.Errorf(
						"expected effective gas price %s, got %s",
						tt.wantReceipt.EffectiveGasPrice,
						receipt.EffectiveGasPrice,
					)
				}
			} else if receipt != nil {
				t.Errorf("expected nil receipt, got %+v", receipt)
			}

			if tt.mock.ReceiptCalls != 1 {
				t.Errorf("expected 1 GetTransactionReceipt call, got %d", tt.mock.ReceiptCalls)
			}
		})
	}
}

func TestGetChainID(t *testing.T) {
	expectedErr := errors.New("RPC connection failed")

	tests := []struct {
		name        string
		mock        *MockEthereumRPC
		wantChainID *big.Int
		wantErr     error
	}{
		{
			name: "success - Sepolia",
			mock: &MockEthereumRPC{
				ChainIDValue: big.NewInt(11155111),
			},
			wantChainID: big.NewInt(11155111),
		},
		{
			name: "RPC error",
			mock: &MockEthereumRPC{
				ChainIDErr: expectedErr,
			},
			wantErr: expectedErr,
		},
		{
			name: "nil chain ID",
			mock: &MockEthereumRPC{
				ChainIDValue: nil,
			},
			wantErr: ErrEmptyChainID,
		},
		{
			name: "success - Mainnet",
			mock: &MockEthereumRPC{
				ChainIDValue: big.NewInt(1),
			},
			wantChainID: big.NewInt(1),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &Client{
				client: tt.mock,
			}

			chainID, err := client.GetChainID(context.Background())

			if tt.mock.ChainIDCalls != 1 {
				t.Errorf("expected ChainID to be called once, got %d", tt.mock.ChainIDCalls)
			}

			if tt.wantErr != nil {
				if err == nil {
					t.Fatal("expected error, got nil")
				}

				if !errors.Is(err, tt.wantErr) && !strings.Contains(err.Error(), tt.wantErr.Error()) {
					t.Errorf("expected error containing %q, got %q", tt.wantErr, err)
				}

				if chainID != nil {
					t.Errorf("expected nil chain ID, got %s", chainID)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if chainID == nil {
				t.Fatal("expected chainID, got nil")
			}

			if chainID.Cmp(tt.wantChainID) != 0 {
				t.Errorf("expected chain ID %s, got %s", tt.wantChainID, chainID)
			}
		})
	}
}
