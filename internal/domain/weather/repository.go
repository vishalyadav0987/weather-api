package domain

import (
	"context"
	"time"
)

type Cache interface {
	Get(ctx context.Context, key string) (*Weather, error)
	Set(ctx context.Context, key string, value *Weather, ttl time.Duration) error
}

type WeatherProvider interface {
	Fetch(city string) (*Weather, error)
}
