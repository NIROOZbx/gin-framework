package main

import (
	"log"

	"github.com/gin-gonic/gin"
)

func LoggerMiddleware() gin.HandlerFunc{
	return func(c *gin.Context){
		log.Println("Requesting from the server with",c.Request.Method,"and url of",c.Request.URL)
		c.Next()

		log.Println("Response got from the server with ",c.Writer.Status())
	}
}

func simpleHandler(c *gin.Context){

	log.Println("HandlerFunc running")

	c.JSON(200, gin.H{"message":"Hello user"})

}

func main() {

	router := gin.New()
	router.Use(LoggerMiddleware())

	router.GET("/",simpleHandler)


	router.Run(":6000")
}