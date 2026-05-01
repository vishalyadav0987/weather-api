package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort       string
	RedisURL      string
	WeatherAPIKey string
}

func MustLoad() *Config {
	err := godotenv.Load()

	if err != nil {
		log.Println("No .env file found")
	}

	return &Config{
		AppPort:       os.Getenv("APP_PORT"),
		RedisURL:      os.Getenv("REDIS_URL"),
		WeatherAPIKey: os.Getenv("WEATHER_API_KEY"),
	}
}
