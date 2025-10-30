package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)


type Product struct{
	ProductName string `json:"prod_name"`
	ProdId int `json:"prod_id"`
}

var allProducts []Product

func productHandler(c *gin.Context){

	var p1 Product

	if err:=c.ShouldBindJSON(&p1); err!=nil{
		c.JSON(http.StatusForbidden,gin.H{"message":"Error adding product"})
		return
	}
	allProducts=append(allProducts, p1)
	fmt.Println(p1)
	fmt.Println(allProducts)

	c.JSON(200,gin.H{"message":"Added product succesfully"})
}

func getProduct(c *gin.Context){
	c.JSON(200, gin.H{"message":allProducts})
}

func main() {
	router := gin.Default()


	router.POST("/addProduct", productHandler)
	router.GET("/getProduct", getProduct)



	router.Run(":8000")
}