package middlewares

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware expects an X-User-Id header to simulate authentication.
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetHeader("X-User-Id")

		if userID == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			c.Abort()
			return
		}

		ctx := context.WithValue(c.Request.Context(), "userID", userID)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
