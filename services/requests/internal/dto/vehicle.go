package dto

import "github.com/google/uuid"

type CreateVehicleDTO struct {
	UserID       uuid.UUID
	Make         string
	Model        string
	Year         int
	LicensePlate string
	Metadata     map[string]any
}

type UpdateVehicleDTO struct {
	ID           uuid.UUID
	UserID       uuid.UUID
	Make         string
	Model        string
	Year         int
	LicensePlate string
	Metadata     map[string]any
}
