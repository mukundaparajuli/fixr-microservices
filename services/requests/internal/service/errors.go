package service

import "errors"

var (
	ErrUserProfileAlreadyExists = errors.New("user profile already exists")
	ErrUserProfileNotFound      = errors.New("user profile not found")
	ErrFixrProfileAlreadyExists = errors.New("fixr profile already exists")
	ErrFixrProfileNotFound      = errors.New("fixr profile not found")
	ErrCategoryAlreadyExists    = errors.New("category already exists")
	ErrCategoryNotFound         = errors.New("category not found")
	ErrRequestNotFound          = errors.New("request not found")
	ErrVehicleNotFound          = errors.New("vehicle not found")
	ErrInvalidRequestStatus     = errors.New("invalid request status")
	ErrForbidden                = errors.New("forbidden")
)
