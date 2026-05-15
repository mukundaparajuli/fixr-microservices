package service

import (
	"context"
	"errors"

	"github.com/mukundaparajuli/fixr/auth/internal/config/model"
	"github.com/mukundaparajuli/fixr/auth/internal/dto"
	"github.com/mukundaparajuli/fixr/auth/internal/repository"
)

var (
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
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
	existing, _ := s.userRepo.GetByEmail(ctx, req.Email)
	if existing != nil {
		return ErrUserAlreadyExists
	}

	hash, err := s.passwordService.Hash(req.Password)
	if err != nil {
		return err
	}

	user := &model.User{
		Email:        req.Email,
		PhoneNumber:  &req.PhoneNumber,
		PasswordHash: hash,
		AccountType:  req.AccountType,
	}

	return s.userRepo.Create(ctx, user)
}

// LOGIN FLOW
func (s *AuthService) Login(ctx context.Context, email, password string) (*dto.AuthResponseDTO, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if user == nil || !s.passwordService.Verify(user.PasswordHash, password) {
		return nil, ErrInvalidCredentials
	}

	accessToken, err := s.jwtService.GenerateAccessToken(user.ID)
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

	newAccess, err := s.jwtService.GenerateAccessToken(userID)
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
func (s *AuthService) ForgotPassword(ctx context.Context, email string) error {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		// Return success even if user not found (security best practice)
		return nil
	}

	if user == nil {
		// Return success even if user not found (security best practice)
		return nil
	}

	// TODO: Implement password reset token generation and email sending
	// For now, just return success
	return nil
}

// RESET PASSWORD FLOW
func (s *AuthService) ResetPassword(ctx context.Context, token, newPassword string) error {
	// TODO: Implement password reset token validation
	// This should:
	// 1. Validate the reset token
	// 2. Hash the new password
	// 3. Update the user's password hash
	// 4. Mark the reset token as used
	return errors.New("password reset not yet implemented")
}
