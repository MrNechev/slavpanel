package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func AdminMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		isAdmin := ctx.GetBool("IsAdmin")
		if !isAdmin {
			ctx.Redirect(http.StatusSeeOther, "/")
			ctx.Abort()
			return
		}
		ctx.Next()
	}
}

// func AdminOnly() gin.HandlerFunc {
// 	return func(c *gin.Context) {
// 		isAdmin := c.GetBool("IsAdmin")
// 		if !isAdmin {
// 			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Access denied"})
// 			return
// 		}
// 		c.Next()
// 	}
// }
