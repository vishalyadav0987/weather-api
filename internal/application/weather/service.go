package app

import (
	"context"

	domain "github.com/vishalyadav0987/weather-api/internal/domain/weather"
)

type WeatherService interface {
	GetWeather(ctx context.Context, city string) (*domain.Weather, error)
}
