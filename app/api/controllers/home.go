package controller

import (
	"net/http"

	"slavpanel/app/api/business"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (c Controller) Home(ctx *gin.Context) {

	weather, err := business.GetWeather(c.appConfig.WeatherApiKey, "Sofia,BG")
	if err != nil {
		logrus.Println(err)
		ctx.HTML(http.StatusOK, "home", gin.H{
			"Title":      "Home",
			"IsLoggedIn": ctx.GetBool("IsLoggedIn"),
			"IsAdmin":    ctx.GetBool("IsAdmin"),
			"Username":   ctx.GetString("Username"),
			"WeatherErr": "Unable to fetch weather data",
		})
		return
	}
	//weather := models.WeatherData{}

	todayFact, err := business.GetRandomFactOfTheDay()
	if err != nil {
		ctx.HTML(http.StatusOK, "home", gin.H{
			"Title":      "Home",
			"IsLoggedIn": ctx.GetBool("IsLoggedIn"),
			"IsAdmin":    ctx.GetBool("IsAdmin"),
			"Username":   ctx.GetString("Username"),
			"Weather":    weather,
			"FactErr":    "Unable to fetch fact",
		})
		return
	}
	tf := todayFact.Text
	//logrus.Println("today: ", todayFact)

	fact, err := business.GetRandomFact()
	if err != nil {
		ctx.HTML(http.StatusOK, "home", gin.H{
			"Title":      "Home",
			"IsLoggedIn": ctx.GetBool("IsLoggedIn"),
			"IsAdmin":    ctx.GetBool("IsAdmin"),
			"Username":   ctx.GetString("Username"),
			"Weather":    weather,
			"TodayFact":  todayFact,
			"FactErr":    "Unable to fetch fact",
		})
		return
	}
	f := fact.Text
	//logrus.Println("random: ", fact)

	data := gin.H{
		"Title":      "Home",
		"IsLoggedIn": ctx.GetBool("IsLoggedIn"),
		"IsAdmin":    ctx.GetBool("IsAdmin"),
		"Username":   ctx.GetString("Username"),
		"Weather":    weather,
		"TodayFact":  tf,
		"Fact":       f,
	}

	ctx.HTML(http.StatusOK, "home", data)
}
