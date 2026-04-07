package repository

import "time"

type UserRepository interface {
	CreateIfNotExists(userID string) error
}

type RoomRepository interface {
	CreateIfNotExists(roomID string) error
	SetInactive(roomID string) error
}

type ParticipantRepository interface {
	JoinRoom(roomID, userID string) error
	LeaveRoom(roomID, userID string) error
	GetActiveParticipants(roomID string) ([]string, error)
	HasActiveParticipants(roomID string) (bool, error)
}

type Participant struct {
	RoomID   string
	UserID   string
	JoinedAt time.Time
	LeftAt   *time.Time
}
