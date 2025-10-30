package main

import (
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func loggerMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {
		startTime := time.Now()
		log.Printf("--> Request Start: %s %s\n", c.Request.Method, c.Request.URL.Path)
		c.Next()

		duration := time.Since(startTime)

		statusCode := c.Writer.Status()
		log.Printf("<-- Request End: %d %s %s (%v)\n", statusCode, c.Request.Method, c.Request.URL.Path, duration)
	}

}
func AuthMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {
		fmt.Println("Authentication middleware running")
		data, err := c.Cookie("user")

		if err != nil || data != "abc123" {
			c.JSON(404, gin.H{"message": "StatusUnauthorized"})
			c.Abort()
			return
		}

		c.Next()

	}
}

func loginHandle(c *gin.Context) {
	fmt.Println("Login handle function running")
	c.SetCookie("user", "abc123", 3600, "/", "localhost", false, true)
	c.JSON(200, gin.H{"message": "You are logged in"})

}

func main() {
	router := gin.New()
	router.Use(loggerMiddleware())
	router.GET("/", func(c *gin.Context) {
		fmt.Println("Handler running")
		c.String(200, "Welcome!")
	})

	router.GET("/login", loginHandle)

	auth := router.Group("/auth")
	{
		auth.Use(AuthMiddleware())

		auth.GET("/home", func(c *gin.Context) {
			c.String(200, "Welcome to Dashboard")
		})
	}

	router.Run(":8080")
}
