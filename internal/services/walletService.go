package services

import (
	"errors"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/dtos"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/models"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/repositories"
	"github.com/gofrs/uuid"
)

type WalletService struct {
	walletRepository repositories.WalletRepository
	transactionRepository repositories.TransactionRepository
}

func NewWalletService(walletRepository repositories.WalletRepository, transactionRepository repositories.TransactionRepository) *WalletService {
	return &WalletService{
		walletRepository: walletRepository,
		transactionRepository: transactionRepository,
	}
}


func (s *WalletService) CreateWalletService(user_id uuid.UUID, dto *dtos.CreateWalletDTO) (*models.Wallet, error) {
	wallet := &models.Wallet{
		WalletID: uuid.Must(uuid.NewV4()),
		UserID: user_id,
		Balance: dto.Amount,
	}
	
	err := s.walletRepository.CreateWallet(wallet)
	if err != nil {
		return nil, err
	}
	return wallet, nil
}

func (s *WalletService) GetWalletService(user_id uuid.UUID) (*models.Wallet, error) {
	wallet, err := s.walletRepository.GetWallet(user_id)
	if err != nil {
		return nil, err
	}
	return wallet, nil
}

func (s *WalletService) DepositService(user_id uuid.UUID, dto *dtos.DepositWalletDTO) (*models.Wallet, error) {
	wallet, err := s.walletRepository.GetWallet(user_id)
	if err != nil {
		return nil, err
	}
	if wallet == nil {
		return nil, errors.New("wallet not found")
	}
	wallet.Balance += dto.Amount
	err = s.walletRepository.UpdateWallet(wallet)
	if err != nil {
		return nil, err
	}

	return wallet, nil
}

func (s *WalletService) WithdrawService(user_id uuid.UUID, dto *dtos.WithdrawWalletDTO) (*models.Wallet, error) {
	wallet, err := s.walletRepository.GetWallet(user_id)
	if err != nil {
		return nil, err
	}
	if wallet == nil {
		return nil, errors.New("wallet not found")
	}

	if wallet.Balance - dto.Amount < 0 {
		return nil, errors.New("insufficient balance")
	}

	wallet.Balance -= dto.Amount
	err = s.walletRepository.UpdateWallet(wallet)
	if err != nil {
		return nil, err
	}
	
	return wallet, nil
}	