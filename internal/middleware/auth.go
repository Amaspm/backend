package middleware

import (
	"net/http"
	"strings"
	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error": "Authorization header required",
			})
			c.Abort()
			return
		}

		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)
		
		// Simple token validation (following warehouse pattern)
		if !strings.HasPrefix(tokenString, "dms_token_") && !strings.HasPrefix(tokenString, "dms_admin_token_") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error": "Invalid token format",
			})
			c.Abort()
			return
		}

		// For now, set a default user_id (in production, extract from token or database)
		c.Set("user_id", 1)

		c.Next()
	}
}