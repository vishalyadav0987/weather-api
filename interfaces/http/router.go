package http

import (
	"github.com/gin-gonic/gin"
)

func SetupRouter(handler *WeatherHandler) *gin.Engine {

	router := gin.Default()

	weather := router.Group("api/v1")
	{
		weather.GET("/weather", handler.GetWeather)
	}

	return router
}
