package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/mukundaparajuli/fixr/requests/internal/config/model"
	"github.com/mukundaparajuli/fixr/requests/internal/dto"
)

func (s *RequestsService) CreateRequest(
	ctx context.Context,
	req dto.CreateRequestDTO,
) (*model.Request, error) {
	status := normalizeRequestStatus(req.Status)
	if !isValidRequestStatus(status) {
		return nil, ErrInvalidRequestStatus
	}

	if _, err := s.GetCategory(ctx, req.CategoryID); err != nil {
		return nil, err
	}

	if _, err := s.GetUserProfile(ctx, req.RequesterID); err != nil {
		return nil, err
	}

	if req.FixerID != nil {
		if _, err := s.GetFixrProfile(ctx, *req.FixerID); err != nil {
			return nil, err
		}
	}

	request := &model.Request{
		Title:       normalizeRequiredString(req.Title),
		Description: normalizeOptionalString(req.Description),
		CategoryID:  req.CategoryID,
		Location:    normalizeOptionalString(req.Location),
		Status:      status,
		RequesterID: req.RequesterID,
		FixerID:     req.FixerID,
	}

	if err := s.requestRepo.Create(ctx, request); err != nil {
		return nil, err
	}

	return request, nil
}

func (s *RequestsService) GetRequest(
	ctx context.Context,
	id uuid.UUID,
) (*model.Request, error) {
	req, err := s.requestRepo.GetByID(ctx, id)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrRequestNotFound
		}
		return nil, err
	}

	return req, nil
}

func (s *RequestsService) ListRequests(
	ctx context.Context,
) ([]*model.Request, error) {
	return s.requestRepo.GetAll(ctx)
}

func (s *RequestsService) UpdateRequest(
	ctx context.Context,
	id uuid.UUID,
	req dto.UpdateRequestDTO,
) (*model.Request, error) {
	request, err := s.GetRequest(ctx, id)
	if err != nil {
		return nil, err
	}

	status := normalizeRequestStatus(req.Status)
	if !isValidRequestStatus(status) {
		return nil, ErrInvalidRequestStatus
	}

	if _, err := s.GetCategory(ctx, req.CategoryID); err != nil {
		return nil, err
	}

	if _, err := s.GetUserProfile(ctx, req.RequesterID); err != nil {
		return nil, err
	}

	if req.FixerID != nil {
		if _, err := s.GetFixrProfile(ctx, *req.FixerID); err != nil {
			return nil, err
		}
	}

	request.Title = normalizeRequiredString(req.Title)
	request.Description = normalizeOptionalString(req.Description)
	request.CategoryID = req.CategoryID
	request.Location = normalizeOptionalString(req.Location)
	request.Status = status
	request.RequesterID = req.RequesterID
	request.FixerID = req.FixerID

	if err := s.requestRepo.Update(ctx, request); err != nil {
		return nil, err
	}

	return request, nil
}

func (s *RequestsService) DeleteRequest(
	ctx context.Context,
	id uuid.UUID,
) error {
	if _, err := s.GetRequest(ctx, id); err != nil {
		return err
	}

	return s.requestRepo.SoftDelete(ctx, id)
}
