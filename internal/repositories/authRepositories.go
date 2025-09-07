package repositories

import (
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/models"
	"gorm.io/gorm"
)

type AuthRepository interface {
	FindUserByEmail(email string) (*models.User, error)
	FindUserByPhone(phone string) (*models.User, error)
	CreateUser(user *models.User) error
}

type authRepository struct {
	db *gorm.DB 
}

func NewAuthRepository(db *gorm.DB) AuthRepository {
	return &authRepository{
		db: db,
	}
}

func (r *authRepository) FindUserByEmail(email string) (*models.User, error) {
	var user models.User
	if err := r.db.Where("email = ?", email).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // User not found
		}
		return nil, err // Other error
	}
	return &user, nil
}


func (r *authRepository) FindUserByPhone(phone string) (*models.User, error) {
	var user models.User
	if err := r.db.Where("phone = ?", phone).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // User not found
		}
		return nil, err // Other error
	}
	return &user, nil
}


func (r *authRepository) CreateUser(user *models.User) error {
	if err := r.db.Create(user).Error; err != nil {
		return err // Return error if user creation fails
	}
	return nil // Return nil if user creation is successful
}
