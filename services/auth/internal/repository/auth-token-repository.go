package repository

import (
	"context"
	"database/sql"

	"github.com/mukundaparajuli/fixr/auth/internal/config/model"
)

type AuthTokenRepository struct {
	db *sql.DB
}

func NewAuthTokenRepository(db *sql.DB) *AuthTokenRepository {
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

	return r.db.QueryRowContext(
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
