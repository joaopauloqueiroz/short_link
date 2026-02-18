package database

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	Client *redis.Client
}

func NewRedis(addr string, password string, db int) (*Redis, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: password,
		DB:       db,
	})

	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	client.SetArgs(ctx, "url_counter", 14776336, redis.SetArgs{
		Mode: "NX",
	})
	return &Redis{Client: client}, nil
}

func (r *Redis) Close() {
	r.Client.Close()
}
