package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ecommerce-backend/database"
	"ecommerce-backend/models"
)

func CreateItem(c *gin.Context) {
	var input models.ItemInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	item := models.Item{
		Name:        input.Name,
		Price:       input.Price,
		Description: input.Description,
	}

	if err := database.DB.Create(&item).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create item"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Item created successfully",
		"item":    item,
	})
}

func GetItems(c *gin.Context) {
	var items []models.Item
	database.DB.Find(&items)

	c.JSON(http.StatusOK, gin.H{
		"items": items,
	})
}