package models

import "time"

type Cart struct {
	ID        uint       `json:"id" gorm:"primaryKey"`
	UserID    uint       `json:"user_id" gorm:"not null"`
	User      User       `json:"user" gorm:"foreignKey:UserID"`
	CartItems []CartItem `json:"cart_items" gorm:"foreignKey:CartID"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type CartItem struct {
	CartID   uint `json:"cart_id" gorm:"not null"`
	ItemID   uint `json:"item_id" gorm:"not null"`
	Item     Item `json:"item" gorm:"foreignKey:ItemID"`
	Quantity int  `json:"quantity" gorm:"default:1"`
}

type AddToCartInput struct {
	ItemID   uint `json:"item_id" binding:"required"`
	Quantity int  `json:"quantity" binding:"min=1"`
}

type CartResponse struct {
	Cart
	TotalAmount float64 `json:"total_amount"`
}