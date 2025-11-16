package business

import (
	"encoding/json"
	"net/http"
	"slavpanel/app/api/models"
	"time"
)

func GetRandomFact() (*models.RandomFact, error) {
	url := "https://uselessfacts.jsph.pl/random.json?language=en"
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var fact models.RandomFact
	if err := json.NewDecoder(resp.Body).Decode(&fact); err != nil {
		return nil, err
	}
	return &fact, nil
}

func GetRandomFactOfTheDay() (*models.RandomFact, error) {
	url := "https://uselessfacts.jsph.pl/today.json?language=en"
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var fact models.RandomFact
	if err := json.NewDecoder(resp.Body).Decode(&fact); err != nil {
		return nil, err
	}
	return &fact, nil
}
