package ethereum

import (
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestParseAddress(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "valid address",
			input:   "0x0000000000000000000000000000000000000001",
			wantErr: false,
		},
		{
			name:    "invalid address",
			input:   "invalid-address",
			wantErr: true,
		},
		{
			name:    "short address",
			input:   "0x123",
			wantErr: true,
		},
		{
			name:    "invalid hex character",
			input:   "0xGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGGG",
			wantErr: true,
		},
		{
			name:    "valid EIP-55",
			input:   "0x52908400098527886E0F7030069857D2E4169EE7",
			wantErr: false,
		},
		{
			name:    "all lower character",
			input:   "0x52908400098527886e0f7030069857d2e4169ee7",
			wantErr: false,
		},
		{
			name:    "all upper character",
			input:   "0xDE709F2102306220921060314715629080E2FB77",
			wantErr: false,
		},
		{
			name:    "inalid EIP-55 checksum",
			input:   "0x52908400098527886E0F7030069857D2E4169Ee7",
			wantErr: true,
		},
		{
			name:    "missing 0x prefix",
			input:   "52908400098527886E0F7030069857D2E4169EE7",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAddress(tt.input)

			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseAddress() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr {
				expected := common.HexToAddress(tt.input)

				if got != expected {
					t.Errorf("got %s, want %s", got.Hex(), expected.Hex())
				}
			}
		})
	}
}
