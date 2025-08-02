package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ecommerce-backend/database"
	"ecommerce-backend/models"
)

func CreateOrder(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var input models.CreateOrderInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Find cart
	var cart models.Cart
	if err := database.DB.Preload("CartItems.Item").Where("id = ? AND user_id = ?", input.CartID, userID).First(&cart).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Cart not found"})
		return
	}

	if len(cart.CartItems) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Cart is empty"})
		return
	}

	// Calculate total amount
	var totalAmount float64
	for _, cartItem := range cart.CartItems {
		totalAmount += cartItem.Item.Price * float64(cartItem.Quantity)
	}

	// Create order
	order := models.Order{
		UserID:      userID.(uint),
		TotalAmount: totalAmount,
		Status:      "confirmed",
	}

	if err := database.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create order"})
		return
	}

	// Create order items from cart items
	for _, cartItem := range cart.CartItems {
		orderItem := models.OrderItem{
			OrderID:  order.ID,
			ItemID:   cartItem.ItemID,
			Quantity: cartItem.Quantity,
			Price:    cartItem.Item.Price,
		}
		database.DB.Create(&orderItem)
	}

	// Clear cart items
	database.DB.Where("cart_id = ?", cart.ID).Delete(&models.CartItem{})

	// Load order with items for response
	database.DB.Preload("OrderItems.Item").First(&order, order.ID)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Order created successfully",
		"order":   order,
	})
}

func GetOrders(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var orders []models.Order
	database.DB.Preload("OrderItems.Item").Where("user_id = ?", userID).Order("created_at desc").Find(&orders)

	c.JSON(http.StatusOK, gin.H{
		"orders": orders,
	})
}