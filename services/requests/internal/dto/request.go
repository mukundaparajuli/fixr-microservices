package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/mukundaparajuli/fixr/requests/internal/config/model"
)

type CreateRequestDTO struct {
	Title       string
	Description *string
	CategoryID  uuid.UUID
	Location    *string
	Status      model.RequestStatus
	RequesterID uuid.UUID
	FixerID     *uuid.UUID
}

type UpdateRequestDTO struct {
	Title       string
	Description *string
	CategoryID  uuid.UUID
	Location    *string
	Status      model.RequestStatus
	RequesterID uuid.UUID
	FixerID     *uuid.UUID
}

type RequestResponseDTO struct {
	ID          uuid.UUID           `json:"id"`
	Title       string              `json:"title"`
	Description *string             `json:"description,omitempty"`
	CategoryID  uuid.UUID           `json:"category_id"`
	Location    *string             `json:"location,omitempty"`
	Status      model.RequestStatus `json:"status"`
	RequesterID uuid.UUID           `json:"requester_id"`
	FixerID     *uuid.UUID          `json:"fixer_id,omitempty"`
	CreatedAt   time.Time           `json:"created_at"`
	UpdatedAt   time.Time           `json:"updated_at"`
	DeletedAt   *time.Time          `json:"deleted_at,omitempty"`
}

func NewRequestResponse(req *model.Request) *RequestResponseDTO {
	return &RequestResponseDTO{
		ID:          req.ID,
		Title:       req.Title,
		Description: req.Description,
		CategoryID:  req.CategoryID,
		Location:    req.Location,
		Status:      req.Status,
		RequesterID: req.RequesterID,
		FixerID:     req.FixerID,
		CreatedAt:   req.CreatedAt,
		UpdatedAt:   req.UpdatedAt,
		DeletedAt:   req.DeletedAt,
	}
}
