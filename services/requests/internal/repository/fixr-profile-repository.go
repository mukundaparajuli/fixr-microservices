package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/mukundaparajuli/fixr/requests/internal/config/model"
	"github.com/mukundaparajuli/fixr/requests/internal/database"
)

type FixrProfileRepository struct {
	db *database.Database
}

func NewFixrProfileRepository(db *database.Database) *FixrProfileRepository {
	return &FixrProfileRepository{db: db}
}

func (r *FixrProfileRepository) Create(
	ctx context.Context,
	profile *model.FixrProfile,
) error {

	query := `
	INSERT INTO fixr_profiles (
		user_id,
		full_name,
		email,
		phone_number,
		location
	)
	VALUES ($1, $2, $3, $4, $5)
	RETURNING id, created_at, updated_at
	`

	return r.db.Pool.QueryRow(
		ctx,
		query,
		profile.UserID,
		profile.FullName,
		profile.Email,
		profile.PhoneNumber,
		profile.Location,
	).Scan(
		&profile.ID,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
}

func (r *FixrProfileRepository) GetByUserID(
	ctx context.Context,
	userID uuid.UUID,
) (*model.FixrProfile, error) {

	query := `
	SELECT id, user_id, full_name, email, phone_number, location, created_at, updated_at
	FROM fixr_profiles
	WHERE user_id = $1
	AND deleted_at IS NULL
	`

	profile := &model.FixrProfile{}

	err := r.db.Pool.QueryRow(ctx, query, userID).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.FullName,
		&profile.Email,
		&profile.PhoneNumber,
		&profile.Location,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return profile, nil
}

func (r *FixrProfileRepository) Update(
	ctx context.Context,
	profile *model.FixrProfile,
) error {

	query := `
	UPDATE fixr_profiles
	SET full_name = $1,
		email = $2,
		phone_number = $3,
		location = $4,
		updated_at = NOW()
	WHERE user_id = $5
	AND deleted_at IS NULL
	RETURNING updated_at
	`

	return r.db.Pool.QueryRow(
		ctx,
		query,
		profile.FullName,
		profile.Email,
		profile.PhoneNumber,
		profile.Location,
		profile.UserID,
	).Scan(&profile.UpdatedAt)
}

func (r *FixrProfileRepository) SoftDelete(
	ctx context.Context,
	userID uuid.UUID,
) error {

	query := `
	UPDATE fixr_profiles
	SET deleted_at = NOW(),
		updated_at = NOW()
	WHERE user_id = $1
	AND deleted_at IS NULL
	`

	_, err := r.db.Pool.Exec(ctx, query, userID)
	return err
}

func (r *FixrProfileRepository) GetAll(
	ctx context.Context,
) ([]*model.FixrProfile, error) {

	query := `
	SELECT id, user_id, full_name, email, phone_number, location, created_at, updated_at
	FROM fixr_profiles
	WHERE deleted_at IS NULL
	`

	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var profiles []*model.FixrProfile

	for rows.Next() {
		profile := &model.FixrProfile{}

		if err := rows.Scan(
			&profile.ID,
			&profile.UserID,
			&profile.FullName,
			&profile.Email,
			&profile.PhoneNumber,
			&profile.Location,
			&profile.CreatedAt,
			&profile.UpdatedAt,
		); err != nil {
			return nil, err
		}

		profiles = append(profiles, profile)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return profiles, nil
}
