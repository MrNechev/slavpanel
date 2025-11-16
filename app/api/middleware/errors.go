package middleware

import (
	"net/http"

	controller "slavpanel/app/api/controllers"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

// ErrorHandler app's global error handler. Defined in this way we can pass variables to be used in the middleware
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		for _, ginErr := range c.Errors {
			logrus.Errorln(ginErr.Error())
		}

		ginErr := c.Errors.Last()
		if ginErr != nil {
			if ctrErr, ok := ginErr.Meta.(controller.Error); ok {
				// status -1 doesn't overwrite existing status code
				if ctrErr.IsAPI() {
					c.JSON(-1, ctrErr.ResponseDataObject())
					return
				}

				// status -1 doesn't overwrite existing status code
				c.HTML(-1, ctrErr.TemplateName, ctrErr.ResponseDataObject())
				return
			}

			// Type assertion failed
			logrus.Errorln("meta object is not of type controller.Error", ginErr.Error())
			c.JSON(http.StatusInternalServerError, "Internal server error occurred")
		}

	}
}
