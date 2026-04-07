package service

type RoomService interface {
	JoinRoom(roomID, userID string) error
	LeaveRoom(roomID, userID string) error
	OnDisconnect(userID string) error
}
