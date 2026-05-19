package service

import (
	"github.com/mukundaparajuli/fixr/requests/internal/repository"
)

type RequestsService struct {
	userProfileRepo *repository.UserProfileRepository
	fixrProfileRepo *repository.FixrProfileRepository
	categoryRepo    *repository.CategoryRepository
	requestRepo     *repository.RequestRepository
	vehicleRepo     *repository.VehicleRepository
}

func NewRequestsService(
	userProfileRepo *repository.UserProfileRepository,
	fixrProfileRepo *repository.FixrProfileRepository,
	categoryRepo *repository.CategoryRepository,
	requestRepo *repository.RequestRepository,
	vehicleRepo *repository.VehicleRepository,
) *RequestsService {
	return &RequestsService{
		userProfileRepo: userProfileRepo,
		fixrProfileRepo: fixrProfileRepo,
		categoryRepo:    categoryRepo,
		requestRepo:     requestRepo,
		vehicleRepo:     vehicleRepo,
	}
}
