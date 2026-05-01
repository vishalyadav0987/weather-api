package redis

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
	domain "github.com/vishalyadav0987/weather-api/internal/domain/weather"
)

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(addr string) *RedisCache {
	rdb := redis.NewClient(&redis.Options{
		Addr: addr,
	})

	return &RedisCache{
		client: rdb,
	}
}

func (r *RedisCache) Get(ctx context.Context, key string) (*domain.Weather, error) {

	val, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, domain.ErrCacheMiss
		}
		return nil, err
	}

	var weather domain.Weather
	err = json.Unmarshal([]byte(val), &weather)
	if err != nil {
		return nil, err
	}

	return &weather, nil
}

func (r *RedisCache) Set(ctx context.Context, key string, value *domain.Weather, ttl time.Duration) error {

	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return r.client.Set(ctx, key, data, ttl).Err()
}
