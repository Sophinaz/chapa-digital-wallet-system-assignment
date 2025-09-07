package hash

import (
	"golang.org/x/crypto/bcrypt"
)

type HashService interface {
	HashPassword(password string) (string, error)
	CheckPasswordHash(password, hash string) bool
}

type hashService struct{}

func NewHashService() HashService {
	return &hashService{}
}


// HashPassword hashes the given password using bcrypt.
func (h *hashService) HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}


// CheckPasswordHash checks if the provided password matches the hashed password.
func (h *hashService) CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}