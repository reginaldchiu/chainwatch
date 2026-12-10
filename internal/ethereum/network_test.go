package ethereum

import (
	"errors"
	"math/big"
	"testing"
)

func TestValidateChainID(t *testing.T) {
	tests := []struct {
		name     string
		actual   *big.Int
		expected *big.Int
		wantErr  error
	}{
		{
			name:     "Sepolia chain ID matches",
			actual:   big.NewInt(11155111),
			expected: big.NewInt(11155111),
			wantErr:  nil,
		},
		{
			name:     "Mainnet chain ID mismatch",
			actual:   big.NewInt(1),
			expected: big.NewInt(11155111),
			wantErr:  ErrUnexpectedChainID,
		},
		{
			name:     "nil actual chain ID",
			actual:   nil,
			expected: big.NewInt(11155111),
			wantErr:  ErrInvalidActualChainID,
		},
		{
			name:     "nil expected chain ID",
			actual:   big.NewInt(11155111),
			expected: nil,
			wantErr:  ErrInvalidExpectedChainID,
		},
		{
			name:     "zero actual chain ID",
			actual:   big.NewInt(0),
			expected: big.NewInt(11155111),
			wantErr:  ErrInvalidActualChainID,
		},
		{
			name:     "negative actual chain ID",
			actual:   big.NewInt(-1),
			expected: big.NewInt(11155111),
			wantErr:  ErrInvalidActualChainID,
		},
		{
			name:     "negative expected chain ID",
			actual:   big.NewInt(11155111),
			expected: big.NewInt(-1),
			wantErr:  ErrInvalidExpectedChainID,
		},
		{
			name:     "zero expected chain ID",
			actual:   big.NewInt(11155111),
			expected: big.NewInt(0),
			wantErr:  ErrInvalidExpectedChainID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateChainID(tt.actual, tt.expected)

			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				return
			}

			if !errors.Is(err, tt.wantErr) {
				t.Errorf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}
