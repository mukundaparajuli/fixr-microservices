package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/mukundaparajuli/fixr/requests/internal/config/model"
	"github.com/mukundaparajuli/fixr/requests/internal/dto"
)

func (s *RequestsService) CreateVehicle(
	ctx context.Context,
	req dto.CreateVehicleDTO,
) (*model.Vehicle, error) {
	if _, err := s.GetUserProfile(ctx, req.UserID); err != nil {
		return nil, err
	}

	vehicle := &model.Vehicle{
		UserID:       req.UserID,
		Make:         normalizeRequiredString(req.Make),
		Model:        normalizeRequiredString(req.Model),
		Year:         req.Year,
		LicensePlate: normalizeRequiredString(req.LicensePlate),
		Metadata:     req.Metadata,
	}

	if err := s.vehicleRepo.Create(ctx, vehicle); err != nil {
		return nil, err
	}

	return vehicle, nil
}

func (s *RequestsService) GetVehicle(
	ctx context.Context,
	id uuid.UUID,
) (*model.Vehicle, error) {
	vehicle, err := s.vehicleRepo.GetByID(ctx, id)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrVehicleNotFound
		}
		return nil, err
	}

	return vehicle, nil
}

func (s *RequestsService) ListVehiclesByUser(
	ctx context.Context,
	userID uuid.UUID,
) ([]*model.Vehicle, error) {
	return s.vehicleRepo.GetByUserID(ctx, userID)
}

func (s *RequestsService) UpdateVehicle(
	ctx context.Context,
	req dto.UpdateVehicleDTO,
) (*model.Vehicle, error) {
	vehicle, err := s.GetVehicle(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	if _, err := s.GetUserProfile(ctx, req.UserID); err != nil {
		return nil, err
	}

	vehicle.UserID = req.UserID
	vehicle.Make = normalizeRequiredString(req.Make)
	vehicle.Model = normalizeRequiredString(req.Model)
	vehicle.Year = req.Year
	vehicle.LicensePlate = normalizeRequiredString(req.LicensePlate)
	vehicle.Metadata = req.Metadata

	if err := s.vehicleRepo.Update(ctx, vehicle); err != nil {
		return nil, err
	}

	return vehicle, nil
}

func (s *RequestsService) DeleteVehicle(
	ctx context.Context,
	id uuid.UUID,
) error {
	if _, err := s.GetVehicle(ctx, id); err != nil {
		return err
	}

	return s.vehicleRepo.SoftDelete(ctx, id)
}
