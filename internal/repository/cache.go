package repository

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

const cacheTTL = 24 * time.Hour

type Cache struct {
	client *redis.Client
}

func NewCache(addr string) *Cache {
	return &Cache{
		client: redis.NewClient(&redis.Options{Addr: addr}),
	}
}

func (c *Cache) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

func (c *Cache) Close() error {
	return c.client.Close()
}

func cacheKey(code string) string {
	return "link:" + code
}

func (c *Cache) Set(ctx context.Context, code, originalURL string) error {
	return c.client.Set(ctx, cacheKey(code), originalURL, cacheTTL).Err()
}

func (c *Cache) Get(ctx context.Context, code string) (string, bool, error) {
	val, err := c.client.Get(ctx, cacheKey(code)).Result()
	if err == redis.Nil {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return val, true, nil
}
