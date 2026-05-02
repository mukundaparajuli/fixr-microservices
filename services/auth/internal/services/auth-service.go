// service/auth_service.go
package service

import "myapp/internal/repository"

type AuthService struct {
	repo *repository.AuthRepository
}

func NewAuthService(repo *repository.AuthRepository) *AuthService {
	return &AuthService{
		repo: repo,
	}
}

func (s *AuthService) Register(email, password string) (string, error) {
	// business logic here

	return s.repo.CreateUser(email, password)
}
