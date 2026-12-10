package ethereum

import (
	"errors"
	"fmt"
	"math/big"
)

var (
	ErrInvalidExpectedChainID = errors.New("invalid expected chain ID")
	ErrInvalidActualChainID   = errors.New("invalid actual chain ID")
	ErrUnexpectedChainID      = errors.New("unexpected Ethereum chain ID")
)

func ValidateChainID(actual, expected *big.Int) error {
	if expected == nil || expected.Sign() <= 0 {
		return ErrInvalidExpectedChainID
	}

	if actual == nil || actual.Sign() <= 0 {
		return ErrInvalidActualChainID
	}

	if actual.Cmp(expected) != 0 {
		return fmt.Errorf("%w: expected %s, got %s", ErrUnexpectedChainID, expected, actual)
	}

	return nil
}
