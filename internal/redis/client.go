package redis

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	ConfigIsBlankErr = errors.New("redis.New(): config is empty")
	NotFoundErr      = errors.New("key not found")
)

type Options struct {
	Addr     string
	Password string
	DB       int
}

type Redis struct {
	client *redis.Client
}

func New(o *Options) (*Redis, error) {
	log.Println("redis.New(): initialize conn with redis")
	if o == nil {
		return nil, ConfigIsBlankErr
	}

	redisOpts := &redis.Options{
		Addr:     o.Addr,
		Password: o.Password,
		DB:       o.DB,
	}
	client := redis.NewClient(redisOpts)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis.New(): connection test failed: %w", err)
	}

	log.Println("redis.New(): initialize conn with redis successful")
	return &Redis{client: client}, nil
}

func (c *Redis) Set(ctx context.Context, key string, value any, expiration time.Duration) error {
	var err error
	if expiration == 0 {
		err = c.client.Set(ctx, key, value, 0).Err()
	} else {
		err = c.client.Set(ctx, key, value, expiration).Err()
	}

	if err != nil {
		return fmt.Errorf("redis.Set(): %w", err)
	}
	return nil
}

func (c *Redis) Get(ctx context.Context, key string) (any, error) {
	result, err := c.client.Get(ctx, key).Result()
	if errors.Is(err, redis.Nil) {
		return "", NotFoundErr
	}
	if err != nil {
		return "", fmt.Errorf("redis.Get(): %w", err)
	}
	return result, nil
}

func (c *Redis) Close() {
	if err := c.client.Close(); err != nil {
		log.Println("redis.Close(): %w", err)
	}
}
