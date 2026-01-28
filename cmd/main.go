package main

import (
	"backend_go/internal/db"
	"backend_go/internal/handlers"

	"github.com/gin-gonic/gin"
)

func main() {
	db.InitDB()

	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	r.POST("/personnes", handlers.CreatePersonne)
	r.GET("/personnes", handlers.GetPersonnes)
	r.PUT("/personnes/:id", handlers.UpdatePersonne)
	r.POST("/personnes/delete", handlers.DeletePersonne)

	r.Run(":8001")
}
