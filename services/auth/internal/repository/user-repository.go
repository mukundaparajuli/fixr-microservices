package repository

import (
	"context"
	"errors"

	"github.com/mukundaparajuli/fixr/auth/internal/config/model"
	"github.com/mukundaparajuli/fixr/auth/internal/database"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository struct {
	db *database.Database
}

type CreateUserDTO struct {
	Email        string
	PhoneNumber  string
	PasswordHash string
	AccountType  string
}

func NewUserRepository(db *database.Database) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(
	ctx context.Context,
	user *model.User,
) error {

	query := `
	INSERT INTO users (
		email,
		phone_number,
		password_hash,
		account_type
	)
	VALUES ($1, $2, $3, $4)
	RETURNING id, created_at, updated_at
	`

	return r.db.Pool.QueryRow(
		ctx,
		query,
		user.Email,
		user.PhoneNumber,
		user.PasswordHash,
		user.AccountType,
	).Scan(
		&user.ID,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
}

func (r *UserRepository) GetByID(
	ctx context.Context,
	id string,
) (*model.User, error) {

	query := `
	SELECT
		id,
		email,
		phone_number,
		password_hash,
		is_verified,
		account_type,
		created_at,
		updated_at,
		deleted_at
	FROM users
	WHERE id = $1
	AND deleted_at IS NULL
	`

	var user model.User

	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.PhoneNumber,
		&user.PasswordHash,
		&user.IsVerified,
		&user.AccountType,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (r *UserRepository) UpdatePassword(
	ctx context.Context,
	userID string,
	passwordHash string,
) error {

	query := `
	UPDATE users
	SET password_hash = $1, updated_at = NOW()
	WHERE id = $2
	AND deleted_at IS NULL
	`

	result, err := r.db.Pool.Exec(ctx, query, passwordHash, userID)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrUserNotFound
	}

	return nil
}

func (r *UserRepository) GetByEmail(
	ctx context.Context,
	email string,
) (*model.User, error) {

	query := `
	SELECT
		id,
		email,
		phone_number,
		password_hash,
		is_verified,
		account_type,
		created_at,
		updated_at,
		deleted_at
	FROM users
	WHERE email = $1
	AND deleted_at IS NULL
	`

	var user model.User

	err := r.db.Pool.QueryRow(
		ctx,
		query,
		email,
	).Scan(
		&user.ID,
		&user.Email,
		&user.PhoneNumber,
		&user.PasswordHash,
		&user.IsVerified,
		&user.AccountType,
		&user.CreatedAt,
		&user.UpdatedAt,
		&user.DeletedAt,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
