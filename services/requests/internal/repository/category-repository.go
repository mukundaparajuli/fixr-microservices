package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/mukundaparajuli/fixr/requests/internal/config/model"
	"github.com/mukundaparajuli/fixr/requests/internal/database"
)

type CategoryRepository struct {
	db *database.Database
}

func NewCategoryRepository(db *database.Database) *CategoryRepository {
	return &CategoryRepository{db: db}
}

func (r *CategoryRepository) Create(
	ctx context.Context,
	category *model.Category,
) error {

	query := `
	INSERT INTO categories (
		name,
		description
	)
	VALUES ($1, $2)
	RETURNING id, created_at, updated_at
	`

	return r.db.Pool.QueryRow(
		ctx,
		query,
		category.Name,
		category.Description,
	).Scan(
		&category.ID,
		&category.CreatedAt,
		&category.UpdatedAt,
	)
}

func (r *CategoryRepository) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (*model.Category, error) {

	query := `
	SELECT id, name, description, created_at, updated_at
	FROM categories
	WHERE id = $1
	AND deleted_at IS NULL
	`

	c := &model.Category{}

	err := r.db.Pool.QueryRow(ctx, query, id).Scan(
		&c.ID,
		&c.Name,
		&c.Description,
		&c.CreatedAt,
		&c.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return c, nil
}

func (r *CategoryRepository) GetByName(
	ctx context.Context,
	name string,
) (*model.Category, error) {

	query := `
	SELECT id, name, description, created_at, updated_at
	FROM categories
	WHERE name = $1
	AND deleted_at IS NULL
	`

	category := &model.Category{}

	err := r.db.Pool.QueryRow(ctx, query, name).Scan(
		&category.ID,
		&category.Name,
		&category.Description,
		&category.CreatedAt,
		&category.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return category, nil
}

func (r *CategoryRepository) GetAll(
	ctx context.Context,
) ([]*model.Category, error) {

	query := `
	SELECT id, name, description, created_at, updated_at
	FROM categories
	WHERE deleted_at IS NULL
	`

	rows, err := r.db.Pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []*model.Category

	for rows.Next() {
		c := &model.Category{}

		if err := rows.Scan(
			&c.ID,
			&c.Name,
			&c.Description,
			&c.CreatedAt,
			&c.UpdatedAt,
		); err != nil {
			return nil, err
		}

		list = append(list, c)
	}

	return list, rows.Err()
}

func (r *CategoryRepository) Update(
	ctx context.Context,
	category *model.Category,
) error {

	query := `
	UPDATE categories
	SET name = $1,
		description = $2
	WHERE id = $3
	AND deleted_at IS NULL
	RETURNING updated_at
	`

	return r.db.Pool.QueryRow(
		ctx,
		query,
		category.Name,
		category.Description,
		category.ID,
	).Scan(&category.UpdatedAt)
}

func (r *CategoryRepository) SoftDelete(
	ctx context.Context,
	id uuid.UUID,
) error {

	query := `
	UPDATE categories
	SET deleted_at = NOW()
	WHERE id = $1
	AND deleted_at IS NULL
	`

	_, err := r.db.Pool.Exec(ctx, query, id)
	return err
}
