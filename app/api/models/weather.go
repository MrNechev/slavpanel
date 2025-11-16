package models

type WeatherData struct {
	Name    string `json:"name"`
	Main    Main   `json:"main"`
	Weather []struct {
		Description string `json:"description"`
	} `json:"weather"`
}

type Main struct {
	Temp     float64 `json:"temp"`
	Pressure int     `json:"pressure"`
	Humidity int     `json:"humidity"`
}
