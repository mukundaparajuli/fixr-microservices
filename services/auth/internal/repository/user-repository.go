package repository

import "database/sql"

type AuthRepository struct {
	db *sql.DB
}

func NewAuthRepository(db *sql.DB) *AuthRepository {
	return &AuthRepository{
		db: db,
	}
}

func (r *AuthRepository) CreateUser(email, password string) (string, error) {
	query := `
	INSERT INTO users (email, password) VALUES ($1, $2) RETURNING id
	`
	var userID string
	err := r.db.QueryRow(query, email, password).Scan(&userID)
	if err != nil {
		return "", err
	}
	return userID, nil
}
