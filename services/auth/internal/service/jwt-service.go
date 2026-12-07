package service

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTService struct {
	secret string
}

func NewJWTService(secret string) *JWTService {
	return &JWTService{
		secret: secret,
	}
}

// GenerateAccessToken creates a short-lived access token containing the
// caller's identity and role. Downstream services validate this token with the
// shared JWT secret.
func (s *JWTService) GenerateAccessToken(
	userID string,
	email string,
	accountType string,
) (string, error) {

	now := time.Now()
	claims := jwt.MapClaims{
		"sub":          userID,
		"email":        email,
		"account_type": accountType,
		"iat":          now.Unix(),
		"exp":          now.Add(15 * time.Minute).Unix(),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString([]byte(s.secret))
}
