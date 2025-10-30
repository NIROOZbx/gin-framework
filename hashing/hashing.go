package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

var userDB = make(map[string]string)

type User struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func registerHandle(c *gin.Context) {
	var user User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(404, gin.H{"message": "error in handling user"})
		return
	}

	hash, hashErr := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)

	if hashErr != nil {
		c.JSON(404, gin.H{"message": "error in hashing password"})
		return
	}

	userDB[user.Username] = string(hash)

	log.Println("Registered new user:", user.Username) // Server log
	c.JSON(http.StatusCreated, gin.H{"message": "User registered successfully."})
}

func loginHandle(c *gin.Context) {
	var user User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(404, gin.H{"message": "error in handling user"})
		return
	}

	storedHash, exists := userDB[user.Username]

	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password."})
		return
	}

	err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(user.Password))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid username or password."})
		return
	}

	c.SetCookie("user", "abc123", 1000, "/", "localhost", false, true)

	log.Println("User logged in:", user.Username)
	c.JSON(http.StatusOK, gin.H{"message": "Login successful."})

}

func homeHandler(c *gin.Context) {
	val, err := c.Cookie("user")

	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"message": "Please login first"})
		return
	}
	if val != "abc123" {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Invalid session cookie."})
		return
	}

	c.JSON(200, gin.H{"message": "Access granted"})
}

func main() {

	router := gin.Default()

	router.POST("/register", registerHandle)
	router.POST("/login", loginHandle)
	router.GET("/home", homeHandler)

	router.Run(":5000")

}
