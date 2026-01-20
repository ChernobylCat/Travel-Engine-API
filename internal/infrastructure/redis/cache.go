package redis

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/antigravity/travel-engine/internal/domain"
)

type Cache struct {
	client *redis.Client
}

func NewCache(addr string) *Cache {
	return &Cache{
		client: redis.NewClient(&redis.Options{
			Addr: addr,
		}),
	}
}

// Get attempts to retrieve flights from cache
func (c *Cache) Get(ctx context.Context, key string) ([]domain.Flight, error) {
	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var flights []domain.Flight
	err = json.Unmarshal([]byte(val), &flights)
	return flights, err
}

// Set stores flights in cache with TTL
func (c *Cache) Set(ctx context.Context, key string, flights []domain.Flight, ttl time.Duration) error {
	data, err := json.Marshal(flights)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, ttl).Err()
}

// GenerateKey helper
func GenerateKey(req domain.SearchRequest) string {
	return "search:" + req.From + ":" + req.To + ":" + req.Date
}
