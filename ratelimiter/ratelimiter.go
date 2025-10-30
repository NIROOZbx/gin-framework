package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)


var limiter = rate.NewLimiter(5, 10)

func RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {


		if !limiter.Allow() {
			c.JSON(http.StatusTooManyRequests, gin.H{"error": "Too many requests, slow down!",})
			c.Abort() 
			return
		}

	
		c.Next()
	}
}

func main() {
	r := gin.Default()

	// Apply rate limit to all routes
	r.Use(RateLimitMiddleware())

	r.GET("/hello", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Request successful ✅",
		})
	})

	r.Run(":8080")
}
