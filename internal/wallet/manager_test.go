package wallet

import (
	"fmt"
	"sync"
	"testing"
)

func TestAddWalletTableDriven(t *testing.T) {
	tests := []struct {
		name     string
		wallet   Wallet
		addTwice bool
		wantErr  bool
	}{
		{
			name: "valid wallet",
			wallet: Wallet{
				Address: "0x1234567890abcdef1234567890abcdef12345678",
				ChainID: 11155111,
			},
			wantErr: false,
		},
		{
			name: "empty address",
			wallet: Wallet{
				Address: "",
				ChainID: 11155111,
			},
			wantErr: true,
		},
		{
			name: "duplicate wallet",
			wallet: Wallet{
				Address: "0xabcdef1234567890abcdef1234567890abcdef12",
				ChainID: 11155111,
			},
			addTwice: true,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager := NewWalletManager()

			err := manager.AddWallet(tt.wallet)

			if err == nil && tt.addTwice {
				err = manager.AddWallet(tt.wallet)
			}

			if (err != nil) != tt.wantErr {
				t.Errorf("AddWallet() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestAddWallet(t *testing.T) {
	manager := NewWalletManager()

	w := Wallet{
		Address:      "0x1234567890abcdef1234567890abcdef12345678",
		ChainID:      11155111,
		IsMonitoring: false,
	}

	err := manager.AddWallet(w)
	if err != nil {
		t.Fatalf("AddWallet() returned unexpected error: %v", err)
	}

	result, err := manager.GetWallet(w.Address)
	if err != nil {
		t.Fatalf("GetWallet() returned unexpected error: %v", err)
	}

	if result.Address != w.Address {
		t.Errorf("expected address %s, got %s", w.Address, result.Address)
	}

	if result.ChainID != w.ChainID {
		t.Errorf("expected ChainID %d, got %d", w.ChainID, result.ChainID)
	}
}

func TestAddDuplicateWallet(t *testing.T) {
	manager := NewWalletManager()

	w := Wallet{
		Address: "0x1234567890abcdef1234567890abcdef12345678",
		ChainID: 11155111,
	}

	if err := manager.AddWallet(w); err != nil {
		t.Fatalf("first AddWallet() failed: %v", err)
	}

	err := manager.AddWallet(w)
	if err == nil {
		t.Fatal("expected error when adding duplicate wallet, got nil")
	}
}

func TestWalletManagerConcurrentAccess(t *testing.T) {
	manager := NewWalletManager()

	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			address := fmt.Sprintf("0x%040x", i+1)

			w := Wallet{
				Address: address,
				ChainID: 115511,
			}

			if err := manager.AddWallet(w); err != nil {
				t.Errorf("AddWallet failed: %v", err)
				return
			}

			if _, err := manager.GetWallet(address); err != nil {
				t.Errorf("GetWallet failed: %v", err)
			}

			if err := manager.UpdateWallet(w); err != nil {
				t.Errorf("UpdateWallet failed: %v", err)
			}

			if _, err := manager.GetWallet(address); err != nil {
				t.Errorf("GetWallet failed after update: %v", err)
			}
		}(i)
	}

	wg.Wait()

	wallets := manager.ListWallets()

	if len(wallets) != 100 {
		t.Errorf("expected 100 wallets, got %d", len(wallets))
	}
}
