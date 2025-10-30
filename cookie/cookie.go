package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func loginHandle(c *gin.Context) {

	username := c.PostForm("username")
	password := c.PostForm("password")

	fmt.Println("-----The user name is ", username, "and the password is ----", password)

	if username == "harry" && password == "1234" {
		c.SetCookie("user_login", "abc123", 3000, "/", "localhost", false, true)
		c.JSON(http.StatusOK, gin.H{"message": "Login successful!"})
	} else {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid credentials"})
	}

}

func homeHandle(c *gin.Context) {
	_, err := c.Cookie("user_login")

	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"message": "Please login first"})
		return
	}

	c.HTML(200, "index.html", gin.H{"name": "nirooz"})

}

func logoutHandle(c *gin.Context) {
	c.SetCookie("user_login", "", -1, "/", "localhost", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "Logged out successfully"})
	fmt.Println(c.Cookie("user_login"))

}

func formHandle(c *gin.Context) {
	c.File("./form.html")
}

func main() {
	router := gin.Default()

	router.LoadHTMLFiles("index.html")

	router.POST("/login", loginHandle)
	router.GET("/home", homeHandle)
	router.GET("/logout", logoutHandle)
	router.GET("/form", formHandle)

	router.Run(":8000")
}
