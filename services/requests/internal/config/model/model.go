package model

import (
	"time"

	"github.com/google/uuid"
)

type UserProfile struct {
	ID                uuid.UUID
	UserID            uuid.UUID
	FullName          string
	Email             string
	PhoneNumber       string
	ProfilePictureURL *string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         *time.Time
}

type FixrProfile struct {
	ID                uuid.UUID
	UserID            uuid.UUID
	FullName          string
	Email             string
	PhoneNumber       string
	ProfilePictureURL *string
	// later upgrade to PostGIS-friendly type
	Location  *string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type Category struct {
	ID          uuid.UUID
	Name        string
	Description *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

type RequestStatus string

const (
	RequestOpen       RequestStatus = "open"
	RequestInProgress RequestStatus = "in_progress"
	RequestCompleted  RequestStatus = "completed"
	RequestCancelled  RequestStatus = "cancelled"
)

type Request struct {
	ID          uuid.UUID
	Title       string
	Description *string
	Status      RequestStatus
	CategoryID  uuid.UUID
	Location    *string
	RequesterID uuid.UUID
	FixerID     *uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}

type Vehicle struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	Make         string
	Model        string
	Year         int
	LicensePlate string
	Metadata     map[string]any
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time
}
