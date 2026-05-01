package http

import (
	"github.com/gin-gonic/gin"
	app "github.com/vishalyadav0987/weather-api/internal/application/weather"
	domain "github.com/vishalyadav0987/weather-api/internal/domain/weather"
)

type WeatherHandler struct {
	service app.WeatherService
}

func NewWeatherHandler(service app.WeatherService) *WeatherHandler {
	return &WeatherHandler{service: service}
}

func (h *WeatherHandler) GetWeather(ctx *gin.Context) {

	city := ctx.Query("city")

	data, err := h.service.GetWeather(ctx, city)
	if err != nil {

		if err == domain.ErrCityRequired {
			ctx.JSON(400, gin.H{"error": err.Error()})
			return
		}

		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, data)
}
