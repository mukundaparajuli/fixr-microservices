package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/mukundaparajuli/fixr/requests/internal/config/model"
	"github.com/mukundaparajuli/fixr/requests/internal/dto"
)

func (s *RequestsService) CreateUserProfile(
	ctx context.Context,
	req dto.CreateUserProfileDTO,
) (*model.UserProfile, error) {
	existing, err := s.userProfileRepo.GetByUserID(ctx, req.UserID)
	if err == nil && existing != nil {
		return nil, ErrUserProfileAlreadyExists
	}
	if err != nil && !isNotFound(err) {
		return nil, err
	}

	profile := &model.UserProfile{
		UserID:            req.UserID,
		FullName:          normalizeRequiredString(req.FullName),
		Email:             normalizeRequiredString(req.Email),
		PhoneNumber:       normalizeRequiredString(req.PhoneNumber),
		ProfilePictureURL: normalizeOptionalString(req.ProfilePictureURL),
	}

	if err := s.userProfileRepo.Create(ctx, profile); err != nil {
		return nil, err
	}

	return profile, nil
}

func (s *RequestsService) GetUserProfile(
	ctx context.Context,
	userID uuid.UUID,
) (*model.UserProfile, error) {
	profile, err := s.userProfileRepo.GetByUserID(ctx, userID)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrUserProfileNotFound
		}
		return nil, err
	}

	return profile, nil
}

func (s *RequestsService) ListUserProfiles(
	ctx context.Context,
) ([]*model.UserProfile, error) {
	return s.userProfileRepo.GetAll(ctx)
}

func (s *RequestsService) UpdateUserProfile(
	ctx context.Context,
	req dto.UpdateUserProfileDTO,
) (*model.UserProfile, error) {
	profile, err := s.GetUserProfile(ctx, req.UserID)
	if err != nil {
		return nil, err
	}

	profile.FullName = normalizeRequiredString(req.FullName)
	profile.Email = normalizeRequiredString(req.Email)
	profile.PhoneNumber = normalizeRequiredString(req.PhoneNumber)
	profile.ProfilePictureURL = normalizeOptionalString(req.ProfilePictureURL)

	if err := s.userProfileRepo.Update(ctx, profile); err != nil {
		return nil, err
	}

	return profile, nil
}

func (s *RequestsService) DeleteUserProfile(
	ctx context.Context,
	userID uuid.UUID,
) error {
	if _, err := s.GetUserProfile(ctx, userID); err != nil {
		return err
	}

	return s.userProfileRepo.SoftDelete(ctx, userID)
}

func (s *RequestsService) CreateFixrProfile(
	ctx context.Context,
	req dto.CreateFixrProfileDTO,
) (*model.FixrProfile, error) {
	existing, err := s.fixrProfileRepo.GetByUserID(ctx, req.UserID)
	if err == nil && existing != nil {
		return nil, ErrFixrProfileAlreadyExists
	}
	if err != nil && !isNotFound(err) {
		return nil, err
	}

	profile := &model.FixrProfile{
		UserID:            req.UserID,
		FullName:          normalizeRequiredString(req.FullName),
		Email:             normalizeRequiredString(req.Email),
		PhoneNumber:       normalizeRequiredString(req.PhoneNumber),
		ProfilePictureURL: normalizeOptionalString(req.ProfilePictureURL),
		Location:          normalizeOptionalString(req.Location),
	}

	if err := s.fixrProfileRepo.Create(ctx, profile); err != nil {
		return nil, err
	}

	return profile, nil
}

func (s *RequestsService) GetFixrProfile(
	ctx context.Context,
	userID uuid.UUID,
) (*model.FixrProfile, error) {
	profile, err := s.fixrProfileRepo.GetByUserID(ctx, userID)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrFixrProfileNotFound
		}
		return nil, err
	}

	return profile, nil
}

func (s *RequestsService) ListFixrProfiles(
	ctx context.Context,
) ([]*model.FixrProfile, error) {
	return s.fixrProfileRepo.GetAll(ctx)
}

func (s *RequestsService) UpdateFixrProfile(
	ctx context.Context,
	req dto.UpdateFixrProfileDTO,
) (*model.FixrProfile, error) {
	profile, err := s.GetFixrProfile(ctx, req.UserID)
	if err != nil {
		return nil, err
	}

	profile.FullName = normalizeRequiredString(req.FullName)
	profile.Email = normalizeRequiredString(req.Email)
	profile.PhoneNumber = normalizeRequiredString(req.PhoneNumber)
	profile.ProfilePictureURL = normalizeOptionalString(req.ProfilePictureURL)
	profile.Location = normalizeOptionalString(req.Location)

	if err := s.fixrProfileRepo.Update(ctx, profile); err != nil {
		return nil, err
	}

	return profile, nil
}

func (s *RequestsService) DeleteFixrProfile(
	ctx context.Context,
	userID uuid.UUID,
) error {
	if _, err := s.GetFixrProfile(ctx, userID); err != nil {
		return err
	}

	return s.fixrProfileRepo.SoftDelete(ctx, userID)
}
