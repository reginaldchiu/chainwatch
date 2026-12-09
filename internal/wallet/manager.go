package wallet

import (
	"errors"
	"sync"
)

type WalletManager struct {
	mu      sync.RWMutex
	wallets map[string]Wallet
}

var _ WalletRepository = (*WalletManager)(nil)

func NewWalletManager() *WalletManager {
	return &WalletManager{
		wallets: make(map[string]Wallet),
	}
}

func (m *WalletManager) AddWallet(w Wallet) error {
	if w.Address == "" {
		return errors.New("wallet address cannot be empty")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.wallets[w.Address]; exists {
		return errors.New("wallet already exists")
	}

	m.wallets[w.Address] = w

	return nil
}

func (m *WalletManager) GetWallet(address string) (Wallet, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	w, exists := m.wallets[address]

	if !exists {
		return Wallet{}, errors.New("wallet not found")
	}

	return w, nil
}

func (m *WalletManager) RemoveWallet(address string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.wallets[address]; !exists {
		return errors.New("wallet not found")
	}

	delete(m.wallets, address)

	return nil
}

func (m *WalletManager) UpdateWallet(w Wallet) error {
	if w.Address == "" {
		return errors.New("wallet address cannot be empty")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.wallets[w.Address]; !exists {
		return errors.New("wallet not found")
	}

	m.wallets[w.Address] = w

	return nil
}

func (m *WalletManager) ListWallets() []Wallet {
	m.mu.RLock()
	defer m.mu.RUnlock()

	result := make([]Wallet, 0, len(m.wallets))

	for _, w := range m.wallets {
		result = append(result, w)
	}

	return result
}
