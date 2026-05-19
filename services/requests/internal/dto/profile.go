package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/mukundaparajuli/fixr/requests/internal/config/model"
)

type CreateUserProfileDTO struct {
	UserID            uuid.UUID
	FullName          string
	Email             string
	PhoneNumber       string
	ProfilePictureURL *string
}

type UpdateUserProfileDTO struct {
	UserID            uuid.UUID
	FullName          string
	Email             string
	PhoneNumber       string
	ProfilePictureURL *string
}

type CreateFixrProfileDTO struct {
	UserID            uuid.UUID
	FullName          string
	Email             string
	PhoneNumber       string
	ProfilePictureURL *string
	Location          *string
}

type UpdateFixrProfileDTO struct {
	UserID            uuid.UUID
	FullName          string
	Email             string
	PhoneNumber       string
	ProfilePictureURL *string
	Location          *string
}

type UserProfileResponseDTO struct {
	ID                uuid.UUID  `json:"id"`
	UserID            uuid.UUID  `json:"user_id"`
	FullName          string     `json:"full_name"`
	Email             string     `json:"email"`
	PhoneNumber       string     `json:"phone_number"`
	ProfilePictureURL *string    `json:"profile_picture_url,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	DeletedAt         *time.Time `json:"deleted_at,omitempty"`
}

type FixrProfileResponseDTO struct {
	ID                uuid.UUID  `json:"id"`
	UserID            uuid.UUID  `json:"user_id"`
	FullName          string     `json:"full_name"`
	Email             string     `json:"email"`
	PhoneNumber       string     `json:"phone_number"`
	ProfilePictureURL *string    `json:"profile_picture_url,omitempty"`
	Location          *string    `json:"location,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
	DeletedAt         *time.Time `json:"deleted_at,omitempty"`
}

func NewUserProfileResponse(profile *model.UserProfile) *UserProfileResponseDTO {
	return &UserProfileResponseDTO{
		ID:                profile.ID,
		UserID:            profile.UserID,
		FullName:          profile.FullName,
		Email:             profile.Email,
		PhoneNumber:       profile.PhoneNumber,
		ProfilePictureURL: profile.ProfilePictureURL,
		CreatedAt:         profile.CreatedAt,
		UpdatedAt:         profile.UpdatedAt,
		DeletedAt:         profile.DeletedAt,
	}
}

func NewFixrProfileResponse(profile *model.FixrProfile) *FixrProfileResponseDTO {
	return &FixrProfileResponseDTO{
		ID:                profile.ID,
		UserID:            profile.UserID,
		FullName:          profile.FullName,
		Email:             profile.Email,
		PhoneNumber:       profile.PhoneNumber,
		ProfilePictureURL: profile.ProfilePictureURL,
		Location:          profile.Location,
		CreatedAt:         profile.CreatedAt,
		UpdatedAt:         profile.UpdatedAt,
		DeletedAt:         profile.DeletedAt,
	}
}
