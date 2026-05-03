package model

import "time"

type AuthTokenType string

const (
	AuthTokenTypeReset  AuthTokenType = "reset"
	AuthTokenTypeVerify AuthTokenType = "verify"
)

type User struct {
	ID           string
	Email        string
	PhoneNumber  *string
	PasswordHash string
	IsVerified   bool
	AccountType  string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time
}

type RefreshToken struct {
	ID        string
	UserID    string
	TokenHash string
	IsRevoked bool
	ExpiresAt time.Time
	CreatedAt time.Time
}

type AuthToken struct {
	ID        string
	UserID    string
	TokenHash string
	Type      AuthTokenType
	IsRevoked bool
	ExpiresAt time.Time
	UsedAt    *time.Time
	CreatedAt time.Time
}
