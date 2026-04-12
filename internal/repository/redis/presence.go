package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type PresenceRepo struct {
	client *redis.Client
	ctx context.Context
}

func NewPresenceRepo(client *redis.Client) *PresenceRepo {
	return &PresenceRepo{
		client: client,
		ctx: context.Background(),
	}
}

// AddParticipant отмечает участника как активного в комнате, добавляя его ID в множество Redis, связанное с ID комнаты.
func (r *PresenceRepo) AddParticipant(roomID, userID string) error {
	roomKey := fmt.Sprintf("room:%s:participants", roomID)
	if err := r.client.SAdd(r.ctx, roomKey, userID).Err(); err != nil {
		return err
	}

	userKey := fmt.Sprintf("user:%s:rooms", userID)
	if err := r.client.SAdd(r.ctx, userKey, roomID).Err(); err != nil {
		return err
	}

	return nil
}

// RemoveParticipant удаляет участника из множества активных пользователей в комнате.
func (r *PresenceRepo) RemoveParticipant(roomID, userID string) error {
	roomKey := fmt.Sprintf("room:%s:participants", roomID)
	if err := r.client.SRem(r.ctx, roomKey, userID).Err(); err != nil {
		return err
	}

	userKey := fmt.Sprintf("user:%s:rooms", userID)
	if err := r.client.SRem(r.ctx, userKey, roomID).Err(); err != nil {
		return err
	}

	return nil
}

// GetActiveParticipants возвращает список ID активных участников в комнате, извлекая их из множества Redis, связанного с ID комнаты.
func (r *PresenceRepo) GetActiveParticipants(roomID string) ([]string, error) {
	roomKey := fmt.Sprintf("room:%s:participants", roomID)
	return r.client.SMembers(r.ctx, roomKey).Result()
}

// GetActiveParticipantRooms возвращает список ID комнат, в которых пользователь является активным участником, извлекая их из множества Redis, связанного с ID пользователя.
func (r *PresenceRepo) GetActiveParticipantRooms(userID string) ([]string, error) {
	userKey := fmt.Sprintf("user:%s:rooms", userID)
	return r.client.SMembers(r.ctx, userKey).Result()
}
