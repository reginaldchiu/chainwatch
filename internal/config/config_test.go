package config

import (
	"errors"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Setenv("ETHEREUM_RPC_URL", "https://ethereum-sepolia-rpc.publicnode.com")
	t.Setenv("ETHEREUM_CHAIN_ID", "11155111")

	cfg := Load()

	if cfg.EthereumRPCURL != "https://ethereum-sepolia-rpc.publicnode.com" {
		t.Errorf("unexpected RPC URL: %s", cfg.EthereumRPCURL)
	}

	if cfg.EthereumChainID != "11155111" {
		t.Errorf("unexpected Chain ID: %s", cfg.EthereumChainID)
	}
}

func TestParseChainID(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr error
	}{
		{
			name:  "valid Sepolia chain ID",
			input: "11155111",
			want:  "11155111",
		},
		{
			name:    "empty chain ID",
			input:   "",
			wantErr: ErrInvalidChainID,
		},
		{
			name:    "invalid chain ID",
			input:   "abc",
			wantErr: ErrInvalidChainID,
		},
		{
			name:    "zero chain ID",
			input:   "0",
			wantErr: ErrInvalidChainID,
		},
		{
			name:    "negative chain ID",
			input:   "-1",
			wantErr: ErrInvalidChainID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseChainID(tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got.String() != tt.want {
				t.Errorf("expected %s, got %s", tt.want, got.String())
			}
		})
	}
}
