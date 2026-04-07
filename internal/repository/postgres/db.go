package postgres

import "database/sql"

type Repositories struct {
	Users        *UserRepo
	Rooms        *RoomRepo
	Participants *ParticipantRepo
}

func New(db *sql.DB) *Repositories {
	return &Repositories{
		Users:        &UserRepo{db: db},
		Rooms:        &RoomRepo{db: db},
		Participants: &ParticipantRepo{db: db},
	}
}
