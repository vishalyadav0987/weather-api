package weather

import (
	"context"
	"time"

	domain "github.com/vishalyadav0987/weather-api/internal/domain/weather"
)

type WeatherService struct {
	cache    domain.Cache
	provider domain.WeatherProvider
}

func NewWeatherService(cache domain.Cache, provider domain.WeatherProvider) *WeatherService {
	return &WeatherService{
		cache:    cache,
		provider: provider,
	}
}

func (s *WeatherService) GetWeather(ctx context.Context, city string) (*domain.Weather, error) {

	if city == "" {
		return nil, domain.ErrCityRequired
	}

	// Try cache
	data, err := s.cache.Get(ctx, city)
	if err == nil && data != nil {
		return data, nil
	}

	// Fetch from API
	data, err = s.provider.Fetch(city)
	if err != nil {
		return nil, domain.ErrExternalAPIFailed
	}

	// Store in cache (ignore error)
	_ = s.cache.Set(ctx, city, data, 12*time.Hour)

	return data, nil
}
