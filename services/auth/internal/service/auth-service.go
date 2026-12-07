package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/mukundaparajuli/fixr/auth/internal/config/model"
	"github.com/mukundaparajuli/fixr/auth/internal/dto"
	"github.com/mukundaparajuli/fixr/auth/internal/repository"
)

const (
	resetTokenLifetime = 15 * time.Minute
	minPasswordLength  = 8
)

var (
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidEmail       = errors.New("invalid email address")
	ErrWeakPassword       = errors.New("password must be at least 8 characters")
	ErrInvalidAccountType = errors.New("invalid account type")
	ErrInvalidResetToken  = errors.New("invalid or expired reset token")
)

type AuthService struct {
	userRepo            *repository.UserRepository
	refreshRepo         *repository.RefreshTokenRepository
	authTokenRepo       *repository.AuthTokenRepository
	passwordService     *PasswordService
	jwtService          *JWTService
	refreshTokenService *RefreshTokenService
}

func NewAuthService(
	userRepo *repository.UserRepository,
	refreshRepo *repository.RefreshTokenRepository,
	authTokenRepo *repository.AuthTokenRepository,
	passwordService *PasswordService,
	jwtService *JWTService,
	refreshTokenService *RefreshTokenService,
) *AuthService {
	return &AuthService{
		userRepo:            userRepo,
		refreshRepo:         refreshRepo,
		authTokenRepo:       authTokenRepo,
		passwordService:     passwordService,
		jwtService:          jwtService,
		refreshTokenService: refreshTokenService,
	}
}

// REGISTER FLOW
func (s *AuthService) Register(ctx context.Context, req dto.CreateUserDTO) error {
	email := normalizeEmail(req.Email)
	if err := validateEmail(email); err != nil {
		return err
	}

	if len(req.Password) < minPasswordLength {
		return ErrWeakPassword
	}

	accountType := strings.ToLower(strings.TrimSpace(req.AccountType))
	switch accountType {
	case "user", "customer", "fixr":
	default:
		return ErrInvalidAccountType
	}

	existing, err := s.userRepo.GetByEmail(ctx, email)
	if err == nil && existing != nil {
		return ErrUserAlreadyExists
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	hash, err := s.passwordService.Hash(req.Password)
	if err != nil {
		return err
	}

	user := &model.User{
		Email:        email,
		PasswordHash: hash,
		AccountType:  accountType,
	}

	// An empty phone number must be stored as NULL, not as an empty string.
	if phone := strings.TrimSpace(req.PhoneNumber); phone != "" {
		user.PhoneNumber = &phone
	}

	return s.userRepo.Create(ctx, user)
}

// LOGIN FLOW
func (s *AuthService) Login(ctx context.Context, email, password string) (*dto.AuthResponseDTO, error) {
	user, err := s.userRepo.GetByEmail(ctx, normalizeEmail(email))
	if err != nil || user == nil {
		return nil, ErrInvalidCredentials
	}

	if !s.passwordService.Verify(user.PasswordHash, password) {
		return nil, ErrInvalidCredentials
	}

	accessToken, err := s.jwtService.GenerateAccessToken(user.ID, user.Email, user.AccountType)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.refreshTokenService.Create(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	return &dto.AuthResponseDTO{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// REFRESH FLOW
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*dto.AuthResponseDTO, error) {
	userID, err := s.refreshTokenService.Validate(ctx, refreshToken)
	if err != nil {
		return nil, err
	}

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	newAccess, err := s.jwtService.GenerateAccessToken(user.ID, user.Email, user.AccountType)
	if err != nil {
		return nil, err
	}

	newRefresh, err := s.refreshTokenService.Rotate(ctx, refreshToken, userID)
	if err != nil {
		return nil, err
	}

	return &dto.AuthResponseDTO{
		AccessToken:  newAccess,
		RefreshToken: newRefresh,
	}, nil
}

// LOGOUT FLOW
func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	return s.refreshTokenService.Revoke(ctx, refreshToken)
}

// FORGOT PASSWORD FLOW
// The returned token is only exposed by the handler in local/dev environments.
// Production deployments should deliver it through an email provider.
func (s *AuthService) ForgotPassword(ctx context.Context, email string) (string, error) {
	user, err := s.userRepo.GetByEmail(ctx, normalizeEmail(email))
	if err != nil || user == nil {
		// Always behave as success to avoid account enumeration.
		return "", nil
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	rawToken := hex.EncodeToString(raw)
	hash := sha256.Sum256([]byte(rawToken))

	if err := s.authTokenRepo.RevokeAllForUser(ctx, user.ID, model.AuthTokenTypeReset); err != nil {
		return "", err
	}

	token := &model.AuthToken{
		UserID:    user.ID,
		TokenHash: hex.EncodeToString(hash[:]),
		Type:      model.AuthTokenTypeReset,
		ExpiresAt: time.Now().Add(resetTokenLifetime),
	}

	if err := s.authTokenRepo.Create(ctx, token); err != nil {
		return "", err
	}

	return rawToken, nil
}

// RESET PASSWORD FLOW
func (s *AuthService) ResetPassword(ctx context.Context, token, newPassword string) error {
	if len(newPassword) < minPasswordLength {
		return ErrWeakPassword
	}

	if strings.TrimSpace(token) == "" {
		return ErrInvalidResetToken
	}

	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	authToken, err := s.authTokenRepo.GetByHash(ctx, tokenHash, model.AuthTokenTypeReset)
	if err != nil {
		if errors.Is(err, repository.ErrAuthTokenNotFound) {
			return ErrInvalidResetToken
		}
		return err
	}

	if authToken.IsRevoked || authToken.UsedAt != nil || time.Now().After(authToken.ExpiresAt) {
		return ErrInvalidResetToken
	}

	passwordHash, err := s.passwordService.Hash(newPassword)
	if err != nil {
		return err
	}

	if err := s.userRepo.UpdatePassword(ctx, authToken.UserID, passwordHash); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return ErrInvalidResetToken
		}
		return err
	}

	if err := s.authTokenRepo.MarkUsed(ctx, authToken.ID); err != nil {
		return fmt.Errorf("failed to consume reset token: %w", err)
	}

	// Invalidate any other outstanding reset tokens for this user.
	if err := s.authTokenRepo.RevokeAllForUser(ctx, authToken.UserID, model.AuthTokenTypeReset); err != nil {
		return err
	}

	return nil
}

// GET USER FLOW
func (s *AuthService) GetUser(ctx context.Context, userID string) (*dto.UserResponseDTO, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	var phone string
	if user.PhoneNumber != nil {
		phone = *user.PhoneNumber
	}

	return &dto.UserResponseDTO{
		ID:          user.ID,
		Email:       user.Email,
		PhoneNumber: phone,
		AccountType: user.AccountType,
		IsVerified:  user.IsVerified,
	}, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validateEmail(email string) error {
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return ErrInvalidEmail
	}
	return nil
}
