package domain

import (
	"time"

	"gorm.io/gorm"
)

type Wallet struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    uint           `gorm:"uniqueIndex;not null" json:"user_id"`
	Balance   float64        `gorm:"not null;default:0" json:"balance"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type RechargeRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

type ConsumeRequest struct {
	Amount float64 `json:"amount" binding:"required,gt=0"`
}

type BalanceResponse struct {
	Balance float64 `json:"balance"`
}
