package repositories

import (
	"errors"
	"fmt"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/models"
	"github.com/gofrs/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TransactionRepository interface {
	GetTransaction(transaction_id uuid.UUID) (*models.Transaction, error)
	GetTransactionsByWallet(wallet_id uuid.UUID, page int, limit int) ([]*models.Transaction, error)
	GetTransactionsByUser(user_id uuid.UUID, page int, limit int) ([]*models.Transaction, error)
	Transfer(fromID uuid.UUID, toID uuid.UUID, amount float64, description string) (*models.Transaction, error)
}

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) GetTransaction(id uuid.UUID) (*models.Transaction, error) {
	var tx models.Transaction
	if err := r.db.Where("transaction_id = ?", id).First(&tx).Error; err != nil {
		return nil, err
	}
	return &tx, nil
}

func (r *transactionRepository) GetTransactionsByWallet(walletID uuid.UUID, page int, limit int) ([]*models.Transaction, error) {
	var out []*models.Transaction
	err := r.db.
		Where("source_wallet_id = ? OR destination_wallet_id = ?", walletID, walletID).
		Order("created_at DESC, transaction_id DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&out).Error
	return out, err
}


func (r *transactionRepository) GetTransactionsByUser(userID uuid.UUID, page int, limit int) ([]*models.Transaction, error) {
	var out []*models.Transaction
	err := r.db.
		Joins("JOIN wallets w1 ON w1.wallet_id = transactions.source_wallet_id").
		Or("EXISTS (SELECT 1 FROM wallets w2 WHERE w2.wallet_id = transactions.destination_wallet_id AND w2.user_id = ?)", userID).
		Where("w1.user_id = ?", userID).
		Order("created_at DESC, transaction_id DESC").
		Offset((page - 1) * limit).
		Limit(limit).
		Find(&out).Error
	return out, err
}


func (r *transactionRepository) Transfer(fromID uuid.UUID, toID uuid.UUID, amount float64, description string) (*models.Transaction, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be > 0")
	}

	var result *models.Transaction
	// Roll back the transaction if any error occurs
	err := r.db.Transaction(func(tx *gorm.DB) error {
		// sorting them to avoid deadlocks
		a, b := fromID.String(), toID.String()
		firstID, secondID := fromID, toID
		if a > b {
			firstID, secondID = toID, fromID
		}

		// Locking the wallets
		var wallet1, wallet2 models.Wallet
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("wallet_id = ?", firstID).First(&wallet1).Error; err != nil {
			return errors.New("wallet not found")
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("wallet_id = ?", secondID).First(&wallet2).Error; err != nil {
			return errors.New("wallet not found")
		}

		// sort back to original order
		walletFrom, walletTo := wallet1, wallet2
		if wallet1.WalletID != fromID {
			walletFrom, walletTo = wallet2, wallet1
		}


		if walletFrom.Balance < amount {
			return errors.New("insufficient funds")
		}

		// actual transfer
		if err := tx.Model(&walletFrom).Update("balance", walletFrom.Balance-amount).Error; err != nil {
			return err
		}
		if err := tx.Model(&walletTo).Update("balance", walletTo.Balance+amount).Error; err != nil {
			return err
		}

		transaction := &models.Transaction{
			TransactionID:       uuid.Must(uuid.NewV4()),
			SourceWalletID:      walletFrom.WalletID,
			DestinationWalletID: walletTo.WalletID,
			Amount:              amount,
			TransactionType:     "TRANSFER",
			Description:         description,
		}
		if err := tx.Create(transaction).Error; err != nil {
			return err
		}	
		result = transaction
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
