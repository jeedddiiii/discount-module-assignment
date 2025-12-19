package controller

import (
	"discount-module-assignment/dto"
	"discount-module-assignment/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

func CalculateDiscount(c *gin.Context) {

	var req dto.DiscountRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	totalPrice, error := service.CalculateDiscount(c, req)
	if error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": error.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"total_price": totalPrice,
	})

}
