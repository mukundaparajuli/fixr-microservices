package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/mukundaparajuli/fixr/auth/internal/config/model"
	"github.com/mukundaparajuli/fixr/auth/internal/database"
)

var ErrAuthTokenNotFound = errors.New("auth token not found")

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

// GetByHash returns the newest matching token of the requested type.
func (r *AuthTokenRepository) GetByHash(
	ctx context.Context,
	tokenHash string,
	tokenType model.AuthTokenType,
) (*model.AuthToken, error) {

	query := `
	SELECT
		id,
		user_id,
		token_hash,
		type,
		is_revoked,
		expires_at,
		used_at,
		created_at
	FROM auth_tokens
	WHERE token_hash = $1
	AND type = $2
	ORDER BY created_at DESC
	LIMIT 1
	`

	var token model.AuthToken

	err := r.db.Pool.QueryRow(ctx, query, tokenHash, tokenType).Scan(
		&token.ID,
		&token.UserID,
		&token.TokenHash,
		&token.Type,
		&token.IsRevoked,
		&token.ExpiresAt,
		&token.UsedAt,
		&token.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAuthTokenNotFound
		}
		return nil, err
	}

	return &token, nil
}

// MarkUsed marks a token as consumed. It is a no-op-safe conditional update so
// a token cannot be used twice concurrently.
func (r *AuthTokenRepository) MarkUsed(
	ctx context.Context,
	tokenID string,
) error {

	query := `
	UPDATE auth_tokens
	SET used_at = NOW()
	WHERE id = $1
	AND used_at IS NULL
	`

	result, err := r.db.Pool.Exec(ctx, query, tokenID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrAuthTokenNotFound
	}

	return nil
}

// RevokeAllForUser revokes every active token of a given type for a user.
func (r *AuthTokenRepository) RevokeAllForUser(
	ctx context.Context,
	userID string,
	tokenType model.AuthTokenType,
) error {

	query := `
	UPDATE auth_tokens
	SET is_revoked = true
	WHERE user_id = $1
	AND type = $2
	AND is_revoked = false
	`

	_, err := r.db.Pool.Exec(ctx, query, userID, tokenType)
	return err
}
