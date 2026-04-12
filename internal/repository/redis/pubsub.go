package redis

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type PubSubBroker struct {
	client *redis.Client
	ctx   context.Context
	pubsub *redis.PubSub
}

func NewPubSubBroker(client *redis.Client, pubsub *redis.PubSub) *PubSubBroker {
	return &PubSubBroker{
		client: client,
		ctx:   context.Background(),
		pubsub: pubsub,
	}
}

// Publish публикует сообщение в канал Redis для указанного roomID.
func (b *PubSubBroker) Publish(roomID, payload []byte) error {
	roomKey := fmt.Sprintf("chat:room:%s", roomID)
	if err := b.client.Publish(b.ctx, roomKey, payload).Err(); err != nil {
		return err
	}
	return nil
}

// Subscribe подписывается на канал Redis для указанного roomID и возвращает канал для получения сообщений.
func (b *PubSubBroker) Subscribe(roomID string) (<-chan []byte, error) {
	roomKey := fmt.Sprintf("chat:room:%s", roomID)
	if err := b.pubsub.Subscribe(b.ctx, roomKey); err != nil {
		return nil, err
	}

	_, err := b.pubsub.Receive(b.ctx)
	if err != nil {
		return nil, err
	}

	ch := make(chan []byte)
	go func() {
		defer close(ch)
		for msg := range b.pubsub.Channel() {
			ch <- []byte(msg.Payload)
		}
	}()

	return ch, nil
}

func (b *PubSubBroker) Close() error {
	if b.pubsub != nil {
		return b.client.Close()
	}

	return nil
}