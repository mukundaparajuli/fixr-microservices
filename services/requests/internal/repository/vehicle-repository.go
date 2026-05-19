package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/mukundaparajuli/fixr/requests/internal/config/model"
	"github.com/mukundaparajuli/fixr/requests/internal/database"
)

type VehicleRepository struct {
	db *database.Database
}

func NewVehicleRepository(db *database.Database) *VehicleRepository {
	return &VehicleRepository{db: db}
}

func (r *VehicleRepository) Create(
	ctx context.Context,
	v *model.Vehicle,
) error {

	query := `
	INSERT INTO vehicles (
		user_id,
		make,
		model,
		year,
		license_plate,
		metadata
	)
	VALUES ($1, $2, $3, $4, $5, $6)
	RETURNING id, created_at, updated_at
	`

	return r.db.Pool.QueryRow(
		ctx,
		query,
		v.UserID,
		v.Make,
		v.Model,
		v.Year,
		v.LicensePlate,
		v.Metadata,
	).Scan(
		&v.ID,
		&v.CreatedAt,
		&v.UpdatedAt,
	)
}

func (r *VehicleRepository) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (*model.Vehicle, error) {

	query := `
	SELECT id, user_id, make, model, year, license_plate, metadata, created_at, updated_at
	FROM vehicles
	WHERE id = $1
	AND deleted_at IS NULL
	`

	v := &model.Vehicle{}

	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&v.ID,
		&v.UserID,
		&v.Make,
		&v.Model,
		&v.Year,
		&v.LicensePlate,
		&v.Metadata,
		&v.CreatedAt,
		&v.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return v, nil
}

func (r *VehicleRepository) GetByUserID(
	ctx context.Context,
	userID uuid.UUID,
) ([]*model.Vehicle, error) {

	query := `
	SELECT id, user_id, make, model, year, license_plate, metadata, created_at, updated_at
	FROM vehicles
	WHERE user_id = $1
	AND deleted_at IS NULL
	`

	rows, err := r.db.Pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*model.Vehicle

	for rows.Next() {
		v := &model.Vehicle{}

		if err := rows.Scan(
			&v.ID,
			&v.UserID,
			&v.Make,
			&v.Model,
			&v.Year,
			&v.LicensePlate,
			&v.Metadata,
			&v.CreatedAt,
			&v.UpdatedAt,
		); err != nil {
			return nil, err
		}

		list = append(list, v)
	}

	return list, rows.Err()
}

func (r *VehicleRepository) Update(
	ctx context.Context,
	vehicle *model.Vehicle,
) error {

	query := `
	UPDATE vehicles
	SET user_id = $1,
		make = $2,
		model = $3,
		year = $4,
		license_plate = $5,
		metadata = $6
	WHERE id = $7
	AND deleted_at IS NULL
	RETURNING updated_at
	`

	return r.db.Pool.QueryRow(
		ctx,
		query,
		vehicle.UserID,
		vehicle.Make,
		vehicle.Model,
		vehicle.Year,
		vehicle.LicensePlate,
		vehicle.Metadata,
		vehicle.ID,
	).Scan(&vehicle.UpdatedAt)
}

func (r *VehicleRepository) SoftDelete(
	ctx context.Context,
	id uuid.UUID,
) error {

	query := `
	UPDATE vehicles
	SET deleted_at = NOW()
	WHERE id = $1
	AND deleted_at IS NULL
	`

	_, err := r.db.Pool.Exec(ctx, query, id)
	return err
}
