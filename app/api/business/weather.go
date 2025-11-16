package business

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slavpanel/app/api/models"
	"slavpanel/app/foundation/errpkg"
	"time"
)

func GetWeather(apiKey, city string) (*models.WeatherData, error) {
	url := fmt.Sprintf(
		"https://api.openweathermap.org/data/2.5/weather?q=%s&units=metric&appid=%s",
		city, apiKey,
	)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, errpkg.WrapWithContext(err, "[business][GetWeather]", "get request")
	}
	defer resp.Body.Close()

	var data models.WeatherData
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, errpkg.WrapWithContext(err, "[business][GetWeather]", "json decoder")
	}
	return &data, nil
}
