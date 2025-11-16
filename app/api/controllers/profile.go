package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func (c *Controller) Profile(ctx *gin.Context) {
	userID := ctx.GetInt("user_id")
	user, err := c.DB.GetUserByID(userID)
	if err != nil {
		logrus.Errorln("Error fetching profile data:", err)
		ctx.HTML(http.StatusInternalServerError, "error", gin.H{"message": "Unable to fetch profile data"})
		return
	}

	// Render the profile page with user data
	ctx.HTML(http.StatusOK, "profile", gin.H{
		"Title":      "Profile",
		"IsLoggedIn": ctx.GetBool("IsLoggedIn"),
		"IsAdmin":    ctx.GetBool("IsAdmin"),
		"Username":   ctx.GetString("Username"),
		"Profile":    user,
	})
}
