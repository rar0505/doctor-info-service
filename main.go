package main

import (
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/external-doctor/:id", func(c *gin.Context) {
		id := c.Param("id")

		c.JSON(200, gin.H{
			"id":        id,
			"name":      "Dr. Aigerim",
			"specialty": "Cardiologist",
		})
	})

	r.Run(":8081")
}
