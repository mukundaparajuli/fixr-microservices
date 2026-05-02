package repository

func (r *AuthRepository) CreateRefreshToken(userID, token string) error {
	query := `
	INSERT INTO refresh_tokens (user_id, token) VALUES ($1, $2)
	`
	_, err := r.db.Exec(query, userID, token)
	return err
}

func (r *AuthRepository) GetRefreshToken(token string) (string, error) {
	query := `
	SELECT user_id FROM refresh_tokens WHERE token = $1
	`
	var userID string
	err := r.db.QueryRow(query, token).Scan(&userID)
	if err != nil {
		return "", err
	}
	return userID, nil
}

func (r *AuthRepository) RevokeRefreshTokensByUserID(userID string) error {
	query := `
	UPDATE refresh_tokens SET is_revoked = true WHERE user_id = $1
	`
	_, err := r.db.Exec(query, userID)
	return err
}
