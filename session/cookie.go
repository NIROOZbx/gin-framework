package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)


func loginHandle(c *gin.Context){
	c.SetCookie("user_session", "abc1234", 3000,"/", "localhost", false, true)
	c.JSON(200,gin.H{"Message":"Login succesfull"})
}

func homeHandle(c *gin.Context){
	_,err:=c.Cookie("user_session")

	if err!=nil{
		c.JSON(http.StatusUnauthorized,gin.H{"message":"Unuathorized access"})
		return
	}

	c.JSON(200, "Welcome user")
}



func main() {
	router := gin.New()

	router.GET("/login", loginHandle)
	router.GET("/home", homeHandle)



	router.Run(":7000")
}