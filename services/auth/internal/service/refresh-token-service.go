package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/mukundaparajuli/fixr/auth/internal/config/model"
	"github.com/mukundaparajuli/fixr/auth/internal/repository"
)

var (
	ErrInvalidToken = errors.New("invalid refresh token")
	ErrExpiredToken = errors.New("refresh token expired")
	ErrRevokedToken = errors.New("refresh token revoked")
)

type RefreshTokenService struct {
	repo *repository.RefreshTokenRepository
}

func NewRefreshTokenService(repo *repository.RefreshTokenRepository) *RefreshTokenService {
	return &RefreshTokenService{
		repo: repo,
	}
}
func (s *RefreshTokenService) Create(
	ctx context.Context,
	userID string,
) (string, error) {

	raw := make([]byte, 32)

	if _, err := rand.Read(raw); err != nil {
		return "", err
	}

	rawToken := hex.EncodeToString(raw)

	hash := sha256.Sum256([]byte(rawToken))

	token := &model.RefreshToken{
		UserID:    userID,
		TokenHash: hex.EncodeToString(hash[:]),
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}

	err := s.repo.Create(ctx, token)
	if err != nil {
		return "", err
	}

	return rawToken, nil
}
func (s *RefreshTokenService) Validate(
	ctx context.Context,
	rawToken string,
) (string, error) {

	hash := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(hash[:])

	token, err := s.repo.GetByHash(ctx, tokenHash)
	if err != nil {
		return "", ErrInvalidToken
	}

	if token.IsRevoked {
		return "", ErrRevokedToken
	}

	if time.Now().After(token.ExpiresAt) {
		return "", ErrExpiredToken
	}

	return token.UserID, nil
}

func (s *RefreshTokenService) Rotate(
	ctx context.Context,
	oldRawToken string,
	userID string,
) (string, error) {

	// validate old token first
	hash := sha256.Sum256([]byte(oldRawToken))
	oldHash := hex.EncodeToString(hash[:])

	token, err := s.repo.GetByHash(ctx, oldHash)
	if err != nil {
		return "", ErrInvalidToken
	}

	if token.IsRevoked || time.Now().After(token.ExpiresAt) {
		return "", ErrInvalidToken
	}

	// revoke old token
	err = s.repo.Revoke(ctx, token.ID)
	if err != nil {
		return "", err
	}

	// create new token
	return s.Create(ctx, userID)
}

func (s *RefreshTokenService) Revoke(
	ctx context.Context,
	rawToken string,
) error {

	hash := sha256.Sum256([]byte(rawToken))
	tokenHash := hex.EncodeToString(hash[:])

	token, err := s.repo.GetByHash(ctx, tokenHash)
	if err != nil {
		return ErrInvalidToken
	}

	return s.repo.Revoke(ctx, token.ID)
}
