package repository

import (
	"context"
	"database/sql"

	"github.com/mukundaparajuli/fixr/auth/internal/config/model"
)

type RefreshTokenRepository struct {
	db *sql.DB
}

func NewRefreshTokenRepository(db *sql.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) Create(
	ctx context.Context,
	token *model.RefreshToken,
) error {

	query := `
	INSERT INTO refresh_tokens (
		user_id,
		token_hash,
		expires_at
	)
	VALUES ($1, $2, $3)
	RETURNING id, created_at
	`

	return r.db.QueryRowContext(
		ctx,
		query,
		token.UserID,
		token.TokenHash,
		token.ExpiresAt,
	).Scan(
		&token.ID,
		&token.CreatedAt,
	)
}

func (r *RefreshTokenRepository) GetByHash(
	ctx context.Context,
	hash string,
) (*model.RefreshToken, error) {

	query := `
	SELECT
		id,
		user_id,
		token_hash,
		is_revoked,
		expires_at,
		created_at
	FROM refresh_tokens
	WHERE token_hash = $1
	`

	var token model.RefreshToken

	err := r.db.QueryRowContext(
		ctx,
		query,
		hash,
	).Scan(
		&token.ID,
		&token.UserID,
		&token.TokenHash,
		&token.IsRevoked,
		&token.ExpiresAt,
		&token.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &token, nil
}

func (r *RefreshTokenRepository) Revoke(
	ctx context.Context,
	tokenID string,
) error {

	query := `
	UPDATE refresh_tokens
	SET is_revoked = true
	WHERE id = $1
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		tokenID,
	)

	return err
}
