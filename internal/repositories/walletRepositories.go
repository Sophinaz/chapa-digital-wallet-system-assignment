package repositories

import (
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/models"
	"github.com/gofrs/uuid"
	"gorm.io/gorm"
)

type WalletRepository interface {
	CreateWallet(wallet *models.Wallet) error
	GetWallet(user_id uuid.UUID) (*models.Wallet, error)
	UpdateWallet(wallet *models.Wallet) error
}

type walletRepository struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) WalletRepository {
	return &walletRepository{
		db: db,
	}
}

func (r *walletRepository) CreateWallet(wallet *models.Wallet) error {
	if err := r.db.Create(wallet).Error; err != nil {
		return err
	}

	if err := r.db.Create(wallet).Error; err != nil {
		return err
	}
	return nil
}

func (r *walletRepository) GetWallet(user_id uuid.UUID) (*models.Wallet, error) {
	var wallet models.Wallet
	if err := r.db.Where("user_id = ?", user_id).First(&wallet).Error; err != nil {
		return nil, err
	}
	return &wallet, nil
}

func (r *walletRepository) UpdateWallet(wallet *models.Wallet) error {
	if err := r.db.Save(wallet).Error; err != nil {
		return err
	}
	return nil
}
