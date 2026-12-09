package wallet

type WalletService struct {
	repo WalletRepository
}

func NewWalletService(repo WalletRepository) *WalletService {
	return &WalletService{
		repo: repo,
	}
}

func (s *WalletService) AddWallet(w Wallet) error {
	return s.repo.AddWallet(w)
}

func (s *WalletService) GetWallet(address string) (Wallet, error) {
	return s.repo.GetWallet(address)
}

func (s *WalletService) StartMonitoring(address string) error {
	w, err := s.repo.GetWallet(address)
	if err != nil {
		return err
	}

	w.IsMonitoring = true

	return s.repo.UpdateWallet(w)
}

func (s *WalletService) ListWallets() []Wallet {
	return s.repo.ListWallets()
}
