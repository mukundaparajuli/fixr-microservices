package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/mukundaparajuli/fixr/requests/internal/config/model"
	"github.com/mukundaparajuli/fixr/requests/internal/dto"
)

func (s *RequestsService) CreateCategory(
	ctx context.Context,
	req dto.CreateCategoryDTO,
) (*model.Category, error) {
	existing, err := s.categoryRepo.GetByName(ctx, normalizeRequiredString(req.Name))
	if err == nil && existing != nil {
		return nil, ErrCategoryAlreadyExists
	}
	if err != nil && !isNotFound(err) {
		return nil, err
	}

	category := &model.Category{
		Name:        normalizeRequiredString(req.Name),
		Description: normalizeOptionalString(req.Description),
	}

	if err := s.categoryRepo.Create(ctx, category); err != nil {
		return nil, err
	}

	return category, nil
}

func (s *RequestsService) GetCategory(
	ctx context.Context,
	id uuid.UUID,
) (*model.Category, error) {
	category, err := s.categoryRepo.GetByID(ctx, id)
	if err != nil {
		if isNotFound(err) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}

	return category, nil
}

func (s *RequestsService) GetCategoryByName(
	ctx context.Context,
	name string,
) (*model.Category, error) {
	category, err := s.categoryRepo.GetByName(ctx, normalizeRequiredString(name))
	if err != nil {
		if isNotFound(err) {
			return nil, ErrCategoryNotFound
		}
		return nil, err
	}

	return category, nil
}

func (s *RequestsService) ListCategories(
	ctx context.Context,
) ([]*model.Category, error) {
	return s.categoryRepo.GetAll(ctx)
}

func (s *RequestsService) UpdateCategory(
	ctx context.Context,
	req dto.UpdateCategoryDTO,
) (*model.Category, error) {
	category, err := s.GetCategory(ctx, req.ID)
	if err != nil {
		return nil, err
	}

	category.Name = normalizeRequiredString(req.Name)
	category.Description = normalizeOptionalString(req.Description)

	if err := s.categoryRepo.Update(ctx, category); err != nil {
		return nil, err
	}

	return category, nil
}

func (s *RequestsService) DeleteCategory(
	ctx context.Context,
	id uuid.UUID,
) error {
	if _, err := s.GetCategory(ctx, id); err != nil {
		return err
	}

	return s.categoryRepo.SoftDelete(ctx, id)
}
