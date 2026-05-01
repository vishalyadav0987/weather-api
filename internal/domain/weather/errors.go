package domain

import "errors"

var (
	ErrCityRequired      = errors.New("city is required")
	ErrWeatherNotFound   = errors.New("weather data not found")
	ErrCacheMiss         = errors.New("cache miss")
	ErrExternalAPIFailed = errors.New("failed to fetch data from external API")
)
