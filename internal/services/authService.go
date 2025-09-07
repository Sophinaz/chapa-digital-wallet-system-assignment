package services

import (
	"errors"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/infrastructure/hash"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/infrastructure/jwt"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/configs"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/dtos"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/models"
	"github.com/Sophinaz/chapa-digital-wallet-system-assignment/internal/repositories"
	gofrsuuid "github.com/gofrs/uuid"
)

type AuthService struct {
	authRepository repositories.AuthRepository
}

func NewAuthService(authRepository repositories.AuthRepository) *AuthService {
	return &AuthService{
		authRepository: authRepository,
	}
}

func (s *AuthService) SignUpService(userInformation *dtos.UserSignUpDTO) (*models.User, error) {
	user, err := s.authRepository.FindUserByEmail(userInformation.Email)
	if err != nil {
		return nil, err
	}

	if user != nil {
		return nil, errors.New("User already exists")
	}

	user, err = s.authRepository.FindUserByPhone(userInformation.Phone)
	if err != nil {
		return nil, err
	}

	if user != nil {
		return nil, errors.New("User with this phone number already exists")
	}

	id, err := gofrsuuid.NewV4()

	hashService := hash.NewHashService()
	hashedPassword, err := hashService.HashPassword(userInformation.Password)
	if err != nil {
		return nil, err
	}

	newUser := &models.User{
		UserID:           id,
		UserName:     userInformation.UserName,
		PasswordHash: hashedPassword,
		Email:        userInformation.Email,
		FirstName:    userInformation.FirstName,
		LastName:     userInformation.LastName,
		Phone:        userInformation.Phone,
	}

	err = s.authRepository.CreateUser(newUser)
	if err != nil {
		return nil, err
	}


	return newUser, nil
}

func (s *AuthService) LoginService(userInformation *dtos.UserLoginDTO) (*models.User, string, error) {
	user, err := s.authRepository.FindUserByEmail(userInformation.Email)
	if err != nil {
		return nil, "", err
	}
	if user == nil {
		return nil, "", errors.New("invalid email or password")
	}

	hashService := hash.NewHashService()
	if !hashService.CheckPasswordHash(userInformation.Password, user.PasswordHash) {
		return nil, "", errors.New("invalid email or password")
	}

	jwtService := jwt.NewJWT(configs.ENVS.JWTSecretKey, "chapa")

	token, err := jwtService.GenerateToken(
		user.UserID.String(),
		user.UserName,
		user.Email,
		user.FirstName,
		user.LastName,
		user.Phone,
	)
	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}
