package services

import (
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/dtos"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/models"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/repositories"
	"github.com/gofrs/uuid"
)

type TransactionService struct {
	transactionRepository repositories.TransactionRepository
	walletRepository      repositories.WalletRepository
}

func NewTransactionService(transactionRepository repositories.TransactionRepository, walletRepository repositories.WalletRepository) *TransactionService {
	return &TransactionService{
		transactionRepository: transactionRepository,
		walletRepository:      walletRepository,
	}
}

func (s *TransactionService) CreateTransferService(dto *dtos.CreateTransactionDTO) (*models.Transaction, error) {
	transaction, err := s.transactionRepository.Transfer(dto.SourceWalletID, dto.DestinationWalletID, dto.Amount, dto.Description)
	if err != nil {
		return nil, err
	}
	return transaction, nil
}


func (s *TransactionService) GetTransactionService(transaction_id uuid.UUID) (*models.Transaction, error) {
	transaction, err := s.transactionRepository.GetTransaction(transaction_id)
	if err != nil {
		return nil, err
	}
	return transaction, nil
}


func (s *TransactionService) GetTransactionsByWalletService(wallet_id uuid.UUID, page int, limit int) ([]*models.Transaction, error) {
	transactions, err := s.transactionRepository.GetTransactionsByWallet(wallet_id, page, limit)
	if err != nil {
		return nil, err
	}
	return transactions, nil
}


func (s *TransactionService) GetTransactionsByUserService(user_id uuid.UUID, page int, limit int) ([]*models.Transaction, error) {
	transactions, err := s.transactionRepository.GetTransactionsByUser(user_id, page, limit)
	if err != nil {
		return nil, err
	}
	return transactions, nil
}