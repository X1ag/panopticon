package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type Client struct {
	rdb *redis.Client
}

func NewClient(addr string) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	ctx := context.Background()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	return &Client{rdb: rdb}, nil
}

func (c *Client) IncrementCounter(ctx context.Context, userID string) (int64, error) {
	key := "counter:" + userID
	return c.rdb.Incr(ctx, key).Result()
}

func (c *Client) SaveRefreshToken(ctx context.Context, userID, token string, expiry time.Duration) error {
	key := "refresh:" + userID
	return c.rdb.Set(ctx, key, token, expiry).Err()
}

func (c *Client) Close() {
	c.rdb.Close()
}
