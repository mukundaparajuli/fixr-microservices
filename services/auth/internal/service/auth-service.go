package service

import (
	"context"

	"github.com/mukundaparajuli/fixr/auth/internal/repository"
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

// LOGIN RESPONSE
type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// LOGIN FLOW
func (s *AuthService) Login(ctx context.Context, email, password string) (*AuthResponse, error) {

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	if !s.passwordService.Verify(user.PasswordHash, password) {
		return nil, err
	}

	accessToken, err := s.jwtService.GenerateAccessToken(user.ID)
	if err != nil {
		return nil, err
	}

	refreshToken, err := s.refreshTokenService.Create(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	return &AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// REFRESH FLOW
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*AuthResponse, error) {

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

	return &AuthResponse{
		AccessToken:  newAccess,
		RefreshToken: newRefresh,
	}, nil
}
