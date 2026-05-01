package main

import (
	"fmt"
	"log"
	"net/http"

	httpInterface "github.com/vishalyadav0987/weather-api/interfaces/http"
	"github.com/vishalyadav0987/weather-api/internal/config"
	"github.com/vishalyadav0987/weather-api/internal/infrastructure/provider"
	"github.com/vishalyadav0987/weather-api/internal/infrastructure/redis"
	"github.com/vishalyadav0987/weather-api/internal/infrastructure/weather"
)

func main() {

	fmt.Println("🚀 Weather API starting...")

	cfg := config.MustLoad()

	// Redis
	redisCache := redis.NewRedisCache(cfg.RedisURL)

	// External API
	weatherProvider := provider.NewWeatherAPI(cfg.WeatherAPIKey)

	// Service
	service := weather.NewWeatherService(redisCache, weatherProvider)

	// Handler
	handler := httpInterface.NewWeatherHandler(service)

	// Router
	router := httpInterface.SetupRouter(handler)

	fmt.Println("Server running on port:", cfg.AppPort)

	log.Fatal(http.ListenAndServe(":"+cfg.AppPort, router))
}
