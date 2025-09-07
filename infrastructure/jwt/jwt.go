package jwt

import (
	"time"
	"github.com/golang-jwt/jwt/v5"
)

type JWT struct {
	secretKey []byte
	issuer    string
}

type CustomClaims struct {
	UserID    string `json:"user_id"`
	UserName  string `json:"user_name"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"phone"`
	jwt.RegisteredClaims
}

func NewJWT(secretKey string, issuer string) *JWT {
	return &JWT{
		secretKey: []byte(secretKey),
		issuer:    issuer,
	}
}

func (j *JWT) GenerateToken(userID string, userName string, email string, firstName string, lastName string, phone string) (string, error) {
	claims := CustomClaims{
		UserID:    userID,
		UserName:  userName,
		Email:     email,
		FirstName: firstName,
		LastName:  lastName,
		Phone:     phone,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    j.issuer,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(j.secretKey)

	if err != nil {
		return "", err
	}

	return signedToken, nil
}

func (j *JWT) ValidateToken(token string) (CustomClaims, error) {
	claims := CustomClaims{}
	_, err := jwt.ParseWithClaims(token, &claims, func(token *jwt.Token) (interface{}, error) {
		return j.secretKey, nil
	})

	if err != nil {
		return CustomClaims{}, err
	}

	return claims, nil
}