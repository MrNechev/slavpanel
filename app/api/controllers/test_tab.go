package controller

import (
	"database/sql"
	"net/http"
	"slavpanel/app/api/models"

	"github.com/gin-gonic/gin"
)

func (c Controller) TestPost(ctx *gin.Context) {
	var request struct {
		Username string `json:"username"`
	}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	var user models.User
	query := "SELECT email FROM users WHERE username = ?"
	err := c.DB.Conn.QueryRow(query, request.Username).Scan(&user.Email)

	if err != nil {
		if err == sql.ErrNoRows {
			ctx.JSON(http.StatusOK, gin.H{
				"message": "User does not exist",
			})
		} else {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": "Error checking username",
			})
		}
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "User exists",
		"email":   user.Email,
	})
}

func (c Controller) TestTab(ctx *gin.Context) {

	data := gin.H{
		"title":      "TestTab",
		"IsLoggedIn": ctx.GetBool("IsLoggedIn"),
		"IsAdmin":    ctx.GetBool("IsAdmin"),
		"Username":   ctx.GetString("Username"),
	}

	ctx.HTML(http.StatusOK, "test_tab", data)
}
