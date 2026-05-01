package domain

type Weather struct {
	City           string  `json:"city"`
	TemperatureMin float64 `json:"min. temperature"`
	TemperatureMax float64 `json:"max. temperature"`
	Description    string  `json:"description"`
	Humidity       float64 `json:"humidity"`
}

func NewWeather(city, description string, temperatureMin, temperatureMax, humidity float64) *Weather {

	return &Weather{
		City:           city,
		Description:    description,
		TemperatureMax: temperatureMax,
		TemperatureMin: temperatureMin,
		Humidity:       humidity,
	}
}
