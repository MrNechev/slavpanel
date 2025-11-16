package controller

import (
	"slavpanel/app/database"
	"slavpanel/app/foundation/config"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type ErrorType int

const (
	ErrTypeError   = ErrorType(1)
	ErrTypeWarning = ErrorType(2)
	ErrTypeMessage = ErrorType(3)
)

type Error struct {
	UserMessage string
	Type        ErrorType
	//if template name is empty it will call gin.Context JSON, otherwise it will call gin.Context HTML method
	TemplateName string
}

func (e *Error) IsAPI() bool {
	if strings.TrimSpace(e.TemplateName) == "" {
		return true
	}
	return false
}

func (e *Error) ResponseDataObject() gin.H {
	var errors []string
	var warnings []string
	var msg []string

	if e.Type == ErrTypeError {
		errors = append(errors, e.UserMessage)
	} else if e.Type == ErrTypeWarning {
		warnings = append(warnings, e.UserMessage)
	} else if e.Type == ErrTypeMessage {
		msg = append(msg, e.UserMessage)
	} else {
		logrus.Warnln("unsupported error type passed", e.Type, "it will be handled as error")
		errors = append(errors, e.UserMessage)
	}

	data := gin.H{
		"errors":   errors,
		"warnings": warnings,
		"msg":      msg,
	}

	return data
}

type Controller struct {
	DB        *database.DB
	appConfig config.App
}

func New(db *database.DB, appConf config.App) *Controller {
	return &Controller{DB: db, appConfig: appConf}
}
