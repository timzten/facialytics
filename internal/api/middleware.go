package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/timzten/facialytics/internal/config"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")

		if apiKey == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "missing 'X-API-Key' header",
			})
			return
		}

		if apiKey != config.GetEnv("FACIALYTICS_API_KEY", "") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "invalid API key",
			})
			return
		}

		c.Next()
	}
}
