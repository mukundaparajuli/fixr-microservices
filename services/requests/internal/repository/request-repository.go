package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/mukundaparajuli/fixr/requests/internal/config/model"
	"github.com/mukundaparajuli/fixr/requests/internal/database"
)

type RequestRepository struct {
	db *database.Database
}

func NewRequestRepository(db *database.Database) *RequestRepository {
	return &RequestRepository{db: db}
}

func (r *RequestRepository) Create(
	ctx context.Context,
	req *model.Request,
) error {

	query := `
	INSERT INTO requests (
		title,
		description,
		category,
		location,
		status,
		requester_id,
		fixer_id
	)
	VALUES ($1, $2, $3, CASE WHEN $4::text IS NULL OR $4 = '' THEN NULL ELSE ST_GeogFromText($4) END, $5, $6, $7)
	RETURNING id, created_at, updated_at
	`

	return r.db.Pool.QueryRow(
		ctx,
		query,
		req.Title,
		req.Description,
		req.CategoryID,
		req.Location,
		req.Status,
		req.RequesterID,
		req.FixerID,
	).Scan(
		&req.ID,
		&req.CreatedAt,
		&req.UpdatedAt,
	)
}

func (r *RequestRepository) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (*model.Request, error) {

	query := `
	SELECT
		id,
		title,
		description,
		status,
		category,
		CASE WHEN location IS NULL THEN NULL ELSE ST_AsText(location::geometry) END AS location,
		requester_id,
		fixer_id,
		created_at,
		updated_at
	FROM requests
	WHERE id = $1
	AND deleted_at IS NULL
	`

	req := &model.Request{}

	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&req.ID,
		&req.Title,
		&req.Description,
		&req.Status,
		&req.CategoryID,
		&req.Location,
		&req.RequesterID,
		&req.FixerID,
		&req.CreatedAt,
		&req.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return req, nil
}

func (r *RequestRepository) GetAll(
	ctx context.Context,
) ([]*model.Request, error) {

	query := `
	SELECT
		id,
		title,
		description,
		status,
		category,
		CASE WHEN location IS NULL THEN NULL ELSE ST_AsText(location::geometry) END AS location,
		requester_id,
		fixer_id,
		created_at,
		updated_at
	FROM requests
	WHERE deleted_at IS NULL
	`

	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*model.Request

	for rows.Next() {
		req := &model.Request{}

		if err := rows.Scan(
			&req.ID,
			&req.Title,
			&req.Description,
			&req.Status,
			&req.CategoryID,
			&req.Location,
			&req.RequesterID,
			&req.FixerID,
			&req.CreatedAt,
			&req.UpdatedAt,
		); err != nil {
			return nil, err
		}

		list = append(list, req)
	}

	return list, rows.Err()
}

func (r *RequestRepository) Update(
	ctx context.Context,
	req *model.Request,
) error {

	query := `
	UPDATE requests
	SET title = $1,
		description = $2,
		category = $3,
		location = CASE WHEN $4::text IS NULL OR $4 = '' THEN NULL ELSE ST_GeogFromText($4) END,
		status = $5,
		requester_id = $6,
		fixer_id = $7
	WHERE id = $8
	AND deleted_at IS NULL
	RETURNING updated_at
	`

	return r.db.Pool.QueryRow(
		ctx,
		query,
		req.Title,
		req.Description,
		req.CategoryID,
		req.Location,
		req.Status,
		req.RequesterID,
		req.FixerID,
		req.ID,
	).Scan(&req.UpdatedAt)
}

func (r *RequestRepository) SoftDelete(
	ctx context.Context,
	id uuid.UUID,
) error {

	query := `
	UPDATE requests
	SET deleted_at = NOW()
	WHERE id = $1
	AND deleted_at IS NULL
	`

	_, err := r.db.Pool.Exec(ctx, query, id)
	return err
}
