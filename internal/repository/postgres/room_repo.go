package postgres

import "database/sql"

type RoomRepo struct {
	db *sql.DB
}

func (r *RoomRepo) CreateIfNotExists(roomID string) error {
	_, err := r.db.Exec(`
		INSERT INTO rooms (id)
		VALUES ($1)
		ON CONFLICT (id) DO NOTHING
	`, roomID)
	return err
}

func (r *RoomRepo) SetInactive(roomID string) error {
	_, err := r.db.Exec(`
		UPDATE rooms
		SET is_active = false
		WHERE id = $1
	`, roomID)
	return err
}
