package models

import "time"

type Order struct {
	ID          uint        `json:"id" gorm:"primaryKey"`
	UserID      uint        `json:"user_id" gorm:"not null"`
	User        User        `json:"user" gorm:"foreignKey:UserID"`
	TotalAmount float64     `json:"total_amount" gorm:"not null"`
	Status      string      `json:"status" gorm:"default:'pending'"`
	OrderItems  []OrderItem `json:"order_items" gorm:"foreignKey:OrderID"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

type OrderItem struct {
	OrderID  uint    `json:"order_id" gorm:"not null"`
	ItemID   uint    `json:"item_id" gorm:"not null"`
	Item     Item    `json:"item" gorm:"foreignKey:ItemID"`
	Quantity int     `json:"quantity" gorm:"not null"`
	Price    float64 `json:"price" gorm:"not null"`
}

type CreateOrderInput struct {
	CartID uint `json:"cart_id" binding:"required"`
}