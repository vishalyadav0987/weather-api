package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	domain "github.com/vishalyadav0987/weather-api/internal/domain/weather"
)

type WeatherAPI struct {
	apiKey string
	client *http.Client
}

func NewWeatherAPI(apiKey string) *WeatherAPI {
	return &WeatherAPI{
		apiKey: apiKey,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (w *WeatherAPI) Fetch(city string) (*domain.Weather, error) {
	url := fmt.Sprintf(
		"https://weather.visualcrossing.com/VisualCrossingWebServices/rest/services/timeline/%s?unitGroup=us&key=%s&contentType=json",
		city,
		w.apiKey,
	)

	resp, err := w.client.Get(url)
	fmt.Println(resp)
	if err != nil {
		return nil, domain.ErrExternalAPIFailed
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, domain.ErrExternalAPIFailed
	}

	var apiResponse struct {
		Address     string `json:"address"`
		Description string `json:"description"`
		Days        []struct {
			TempMax  float64 `json:"tempmax"`
			TempMin  float64 `json:"tempmin"`
			Humidity float64 `json:"humidity"`
		} `json:"days"`
	}

	err = json.NewDecoder(resp.Body).Decode(&apiResponse)
	if err != nil {
		return nil, err
	}

	if len(apiResponse.Days) == 0 {
		return nil, domain.ErrWeatherNotFound
	}

	day := apiResponse.Days[0]

	weather := domain.NewWeather(
		apiResponse.Address,
		apiResponse.Description,
		day.TempMin,
		day.TempMax,
		day.Humidity,
	)

	return weather, nil
}
