package postgres

import "database/sql"

type UserRepo struct {
	db *sql.DB
}

func (r *UserRepo) CreateIfNotExists(userID string) error {
	_, err := r.db.Exec(`
		INSERT INTO users (id)
		VALUES ($1)
		ON CONFLICT (id) DO NOTHING
	`, userID)
	return err
}
