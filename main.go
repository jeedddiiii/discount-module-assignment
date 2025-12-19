package main

import (
	"discount-module-assignment/controller"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.POST("/discount", func(c *gin.Context) { controller.CalculateDiscount(c) })

	if err := r.Run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
