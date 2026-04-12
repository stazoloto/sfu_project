package redis

import "github.com/redis/go-redis/v9"

type Repositories struct {
	Presence *PresenceRepo
	Chat     *PubSubBroker
}

func New(client *redis.Client, pubsub *redis.PubSub) *Repositories {
	return &Repositories{
		Presence: NewPresenceRepo(client),
		Chat:     NewPubSubBroker(client, pubsub),
	}
}
