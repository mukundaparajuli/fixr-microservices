package repository

import (
	"context"

	"github.com/mukundaparajuli/fixr/auth/internal/config/model"
	"github.com/mukundaparajuli/fixr/auth/internal/database"
)

type AuthTokenRepository struct {
	db *database.Database
}

func NewAuthTokenRepository(db *database.Database) *AuthTokenRepository {
	return &AuthTokenRepository{db: db}
}

func (r *AuthTokenRepository) Create(
	ctx context.Context,
	token *model.AuthToken,
) error {

	query := `
	INSERT INTO auth_tokens (
		user_id,
		token_hash,
		type,
		expires_at
	)
	VALUES ($1, $2, $3, $4)
	RETURNING id, created_at
	`

	return r.db.Pool.QueryRow(
		ctx,
		query,
		token.UserID,
		token.TokenHash,
		token.Type,
		token.ExpiresAt,
	).Scan(
		&token.ID,
		&token.CreatedAt,
	)
}
