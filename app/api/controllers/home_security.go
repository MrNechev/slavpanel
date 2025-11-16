package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (c *Controller) HomeSecurity(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "home_security", gin.H{
		"Title":      "Home Security",
		"IsLoggedIn": ctx.GetBool("IsLoggedIn"),
		"IsAdmin":    ctx.GetBool("IsAdmin"),
		"Username":   ctx.GetString("Username"),
	})
}
