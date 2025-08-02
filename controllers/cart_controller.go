package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ecommerce-backend/database"
	"ecommerce-backend/models"
)

func AddToCart(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var input models.AddToCartInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if item exists
	var item models.Item
	if err := database.DB.First(&item, input.ItemID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		return
	}

	// Find or create cart for user
	var cart models.Cart
	if err := database.DB.Where("user_id = ?", userID).First(&cart).Error; err != nil {
		cart = models.Cart{UserID: userID.(uint)}
		database.DB.Create(&cart)
	}

	// Check if item already in cart
	var cartItem models.CartItem
	if err := database.DB.Where("cart_id = ? AND item_id = ?", cart.ID, input.ItemID).First(&cartItem).Error; err != nil {
		// Create new cart item
		cartItem = models.CartItem{
			CartID:   cart.ID,
			ItemID:   input.ItemID,
			Quantity: input.Quantity,
		}
		if input.Quantity == 0 {
			cartItem.Quantity = 1
		}
		database.DB.Create(&cartItem)
	} else {
		// Update quantity
		if input.Quantity > 0 {
			cartItem.Quantity = input.Quantity
		} else {
			cartItem.Quantity += 1
		}
		database.DB.Save(&cartItem)
	}

	// Load cart with items for response
	database.DB.Preload("CartItems.Item").First(&cart, cart.ID)

	// Calculate total amount
	var totalAmount float64
	for _, cartItem := range cart.CartItems {
		totalAmount += cartItem.Item.Price * float64(cartItem.Quantity)
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Item added to cart successfully",
		"cart":    cart,
		"total_amount": totalAmount,
	})
}

func GetCarts(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var cart models.Cart
	if err := database.DB.Preload("CartItems.Item").Where("user_id = ?", userID).First(&cart).Error; err != nil {
		// If no cart found, return empty cart
		c.JSON(http.StatusOK, gin.H{
			"cart":         nil,
			"total_amount": 0.0,
		})
		return
	}

	// Calculate total amount
	var totalAmount float64
	for _, cartItem := range cart.CartItems {
		totalAmount += cartItem.Item.Price * float64(cartItem.Quantity)
	}

	c.JSON(http.StatusOK, gin.H{
		"cart":         cart,
		"total_amount": totalAmount,
	})
}
