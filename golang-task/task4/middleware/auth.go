package middleware

import (
	"golang-task/task4/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMidderware() gin.HandlerFunc {

	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.Unauthorized(c, "Authorization header is required")
			c.Abort()
			return
		}
		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenStr == authHeader {
			utils.Unauthorized(c, "Bearer token is required")
			c.Abort()
			return
		}

		claims, err := utils.ParseToken(tokenStr)
		if err != nil {
			utils.Unauthorized(c, "invalid token")
			c.Abort()
			return
		}
		c.Set("userId", claims.UserId)
		c.Set("username", claims.Username)
		c.Next()
	}
}
