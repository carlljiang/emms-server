package middleware

import (
	"log"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func CORS() gin.HandlerFunc {
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{
		"Origin", "Content-Type", "Accept", "Authorization",
		"X-Requested-With", "X-Request-ID",
	}
	config.ExposeHeaders = []string{"Content-Length", "X-Request-ID"}
	config.MaxAge = 12 * time.Hour
	config.AllowCredentials = true
	return cors.New(config)
}

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		log.Printf("[HTTP] %s | %3d | %12v | %s %s",
			time.Now().Format("2006-01-02 15:04:05"),
			status,
			latency,
			method,
			path,
		)
	}
}
