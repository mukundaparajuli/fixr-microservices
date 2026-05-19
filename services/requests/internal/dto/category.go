package dto

import (
	"github.com/google/uuid"
)

type CreateCategoryDTO struct {
	Name        string
	Description *string
}

type UpdateCategoryDTO struct {
	ID          uuid.UUID
	Name        string
	Description *string
}
