package wallet

type WalletRepository interface {
	AddWallet(w Wallet) error
	GetWallet(address string) (Wallet, error)
	UpdateWallet(w Wallet) error
	RemoveWallet(address string) error
	ListWallets() []Wallet
}
