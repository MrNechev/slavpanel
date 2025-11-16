package middleware

import (
	"slavpanel/app/database"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

const sessionRefreshInterval = 3600 * 6 // 6 hours

func SessionMiddleware(db *database.DB) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		session := sessions.Default(ctx)
		userID := session.Get("user_id")
		isAdmin := session.Get("is_admin")

		// Set default values
		isLoggedIn := false
		isAdminUser := false
		username := ""

		if userID != nil {
			isLoggedIn = true
			if isAdmin == 1 || isAdmin == true {
				isAdminUser = true
			}

			if userIDInt, ok := userID.(int); ok {
				user, err := db.GetUserByID(userIDInt)
				if err != nil {
					logrus.Errorln("Failed to fetch user from database:", err)
				} else {
					username = user.Username
				}
			} else {
				logrus.Warnf("userID type assertion failed. userID: %v, type: %T", userID, userID)
			}

			refreshSession(session)
		}

		// Make variables accessible in handlers and templates
		ctx.Set("IsLoggedIn", isLoggedIn)
		ctx.Set("IsAdmin", isAdminUser)
		ctx.Set("Username", username)

		ctx.Next()
	}
}

func refreshSession(session sessions.Session) {
	lastActivity := session.Get("last_activity")
	currentTime := time.Now().Unix()

	if lastActivity == nil {
		session.Set("last_avtivity", currentTime)
		session.Save()
		return
	}
	lastAvtivityTime := lastActivity.(int64)
	if currentTime-lastAvtivityTime > sessionRefreshInterval {
		session.Set("last_activity", currentTime)
		session.Options(sessions.Options{
			MaxAge:   86400 * 14,
			Path:     "/",
			HttpOnly: true,
		})
		session.Save()
	}
}
