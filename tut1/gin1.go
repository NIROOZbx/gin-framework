package main

import (
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Product struct {
	ProdName string `json:"prod_name"`
	Id       int	`json:"id"`
	Desc     string `json:"desc"`
}

func userHandle(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"users": "nirooz"})

}

func homeHandle(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Welcome to home"})
}

func pingHandle(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "pong"})
}

var products = []Product{
	{ProdName: "Adidas sandals", Id: 134, Desc: "A good product with nice sole and and comfortbale product for your feet"},
	{ProdName: "Adidas shoes", Id: 167, Desc: "A good product "},
	{ProdName: "Adidas trackps", Id: 567, Desc: "Breathable track wear with multiple colors available "},
}

func ProductHandle(c *gin.Context) {

	idParam := c.Query("id")

	if idParam == "" {
		c.JSON(http.StatusOK, products)
		return
	}

	var found *Product

	for _, val := range products {
		if fmt.Sprintf("%d", val.Id) == idParam {
			found = &val
			break
		}

	}
	if found != nil {
		fmt.Println(found)
		c.JSON(http.StatusOK, found)
	} else {
		c.JSON(http.StatusNotFound, gin.H{"message": "Product not found"})
	}

}

func specificHandle(c *gin.Context) {

	prodId := c.Param("Id")

	c.JSON(http.StatusOK, gin.H{"message": "Recived the params succesfuly", "productId is": prodId})

}

func apiHandle(c *gin.Context) {

	c.JSON(http.StatusOK, gin.H{"Api": []string{"Product", "users"}})

}

func addProduct(c *gin.Context) {

	var pr Product

	if err := c.ShouldBindJSON(&pr); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	products = append(products, pr)
	fmt.Println(products)
	c.JSON(http.StatusOK, gin.H{"message": "Got the data succesfully", "product": pr})

}

func Addmessage(c *gin.Context) {

	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	bodyString := string(bodyBytes)

	c.JSON(http.StatusOK, gin.H{"message": "Got the data", "data": bodyString})
}

func patchProduct(c *gin.Context) {

	id := c.Param("id")

	var updated Product

	for i, val := range products {
		if fmt.Sprintf("%d", val.Id) == id {

			if err:=c.ShouldBindJSON(&updated); err!=nil{
				c.JSON(http.StatusNotFound, gin.H{"message":"not found"})
				return
			}
			products[i] = updated
			fmt.Println("updated products",products)
			c.JSON(http.StatusOK, gin.H{"message": "Product updated", "product": updated})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{"message": "Product not found"})


}

func main() {

	r := gin.Default()


	Api := r.Group("/api")
	{
		Api.GET("/", apiHandle)
		version := Api.Group("v1")
		{
			version.GET("products", ProductHandle)
			version.GET("users", userHandle)
		}

		v2 := Api.Group("v2")
		{
			v2.GET("ping", pingHandle)
		}
	}

	r.GET("/ping", pingHandle)

	r.GET("/home", homeHandle)

	r.GET("/users", userHandle)

	r.GET("/products", ProductHandle)

	r.GET("/products/:id", specificHandle)

	r.POST("/addProduct", addProduct)

	r.POST("/Addmessage", Addmessage)

	r.PATCH("/products/:id", patchProduct)

	fmt.Println("Server started running on http://localhost:8080")
	r.Run(":8080")

}
