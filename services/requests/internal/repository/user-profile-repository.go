package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/mukundaparajuli/fixr/requests/internal/config/model"
	"github.com/mukundaparajuli/fixr/requests/internal/database"
)

type UserProfileRepository struct {
	db *database.Database
}

func NewUserProfileRepository(db *database.Database) *UserProfileRepository {
	return &UserProfileRepository{db: db}
}

func (r *UserProfileRepository) Create(
	ctx context.Context,
	profile *model.UserProfile,
) error {

	query := `
	INSERT INTO user_profiles (
		user_id,
		full_name,
		email,
		phone_number,
		profile_picture_url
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
		profile.ProfilePictureURL,
	).Scan(
		&profile.ID,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
}

func (r *UserProfileRepository) GetByUserID(
	ctx context.Context,
	userID uuid.UUID,
) (*model.UserProfile, error) {

	query := `
	SELECT id, user_id, full_name, email, phone_number, profile_picture_url, created_at, updated_at
	FROM user_profiles
	WHERE user_id = $1
	AND deleted_at IS NULL
	`

	profile := &model.UserProfile{}

	err := r.db.Pool.QueryRow(ctx, query, userID).Scan(
		&profile.ID,
		&profile.UserID,
		&profile.FullName,
		&profile.Email,
		&profile.PhoneNumber,
		&profile.ProfilePictureURL,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return profile, nil
}

func (r *UserProfileRepository) Update(
	ctx context.Context,
	profile *model.UserProfile,
) error {

	query := `
	UPDATE user_profiles
	SET full_name = $1,
		email = $2,
		phone_number = $3,
		profile_picture_url = $4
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
		profile.ProfilePictureURL,
		profile.UserID,
	).Scan(&profile.UpdatedAt)
}

func (r *UserProfileRepository) SoftDelete(
	ctx context.Context,
	userID uuid.UUID,
) error {

	query := `
	UPDATE user_profiles
	SET deleted_at = NOW()
	WHERE user_id = $1
	AND deleted_at IS NULL
	`

	_, err := r.db.Pool.Exec(ctx, query, userID)
	return err
}

func (r *UserProfileRepository) GetAll(
	ctx context.Context,
) ([]*model.UserProfile, error) {

	query := `
	SELECT id, user_id, full_name, email, phone_number, profile_picture_url, created_at, updated_at
	FROM user_profiles
	WHERE deleted_at IS NULL
	`

	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var profiles []*model.UserProfile

	for rows.Next() {
		profile := &model.UserProfile{}

		if err := rows.Scan(
			&profile.ID,
			&profile.UserID,
			&profile.FullName,
			&profile.Email,
			&profile.PhoneNumber,
			&profile.ProfilePictureURL,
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
