package service

import (
	"log"

	"github.com/stazoloto/sfu_project/internal/repository"
)

type roomService struct {
	users        repository.UserRepository
	rooms        repository.RoomRepository
	participants repository.ParticipantRepository
}

func NewRoomService(
	users repository.UserRepository,
	rooms repository.RoomRepository,
	participants repository.ParticipantRepository,
) RoomService {
	return &roomService{
		users:        users,
		rooms:        rooms,
		participants: participants,
	}
}

func (s *roomService) JoinRoom(roomID, userID string) error {
	log.Printf("JoinRoom user=%s room=%s", userID, roomID)

	if err := s.users.CreateIfNotExists(userID); err != nil {
		return err
	}

	if err := s.rooms.CreateIfNotExists(roomID); err != nil {
		return err
	}

	if err := s.participants.JoinRoom(roomID, userID); err != nil {
		return err
	}

	return nil
}

func (s *roomService) LeaveRoom(roomID, userID string) error {
	log.Printf("LeaveRoom user=%s room=%s", userID, roomID)

	if err := s.participants.LeaveRoom(roomID, userID); err != nil {
		return err
	}

	active, err := s.participants.HasActiveParticipants(roomID)
	if err != nil {
		return err
	}

	if !active {
		return s.rooms.SetInactive(roomID)
	}

	return nil
}

func (s *roomService) OnDisconnect(userID string) error {
	log.Printf("Disconnect user=%s", userID)

	// На практике можно:
	// 1) получить все активные комнаты пользователя
	// 2) выйти из каждой
	// (упрощённый вариант)

	// Если хочешь полностью корректно —
	// добавим метод GetActiveRoomsByUser в ParticipantRepository

	return nil
}
