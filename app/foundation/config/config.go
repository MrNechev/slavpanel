package config

import (
	"errors"
	"os"
	"slavpanel/app/database"
	"slavpanel/app/foundation/errpkg"
	"slavpanel/app/foundation/logger"

	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

type App struct {
	WeatherApiKey string `mapstructure:"weatherAPI"`
	FactsApiKey   string `mapstructure:"factsAPI"`
	CallmebotAPI  string `mapstructure:"callmebotAPI"`
	PhoneNumber   string `mapstructure:"phoneNumber"`
}

func ReadConfiguration() (logger.Config, database.Config, App, error) {
	exPath, err := os.Getwd()
	if err != nil {
		logrus.Fatalln("[ReadConfiguration] could not get executable absolute path", err)
	}
	//log.Println(exPath)
	viper.SetConfigName("config")
	viper.SetConfigType("json")
	viper.AddConfigPath(exPath)

	var NotFound viper.ConfigFileNotFoundError
	if err := viper.ReadInConfig(); err != nil {
		if errors.As(err, &NotFound) {
			// Config file not found; ignore error if desired
			return logger.Config{}, database.Config{}, App{}, errpkg.Wrap(err, "ReadConfiguration")
		} else {
			return logger.Config{}, database.Config{}, App{}, errpkg.Wrap(err, "ReadConfiguration")
		}
	}

	var loggerConf logger.Config
	err = viper.UnmarshalKey("logger", &loggerConf)
	if err != nil {
		return logger.Config{}, database.Config{}, App{}, errpkg.Wrap(err, "ReadConfiguration")
	}

	var dbConf database.Config
	err = viper.UnmarshalKey("database", &dbConf)
	if err != nil {
		return logger.Config{}, database.Config{}, App{}, errpkg.Wrap(err, "ReadConfiguration")
	}

	var appConf App
	err = viper.UnmarshalKey("api_keys", &appConf)
	if err != nil {
		return logger.Config{}, database.Config{}, App{}, errpkg.Wrap(err, "ReadConfiguration")
	}

	return loggerConf, dbConf, appConf, nil
}
