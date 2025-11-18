package domain

import (
	"time"

	"gorm.io/gorm"
)

type TransactionType string

const (
	TransactionTypeRecharge TransactionType = "recharge"
	TransactionTypeConsume  TransactionType = "consume"
)

type Transaction struct {
	ID        uint            `gorm:"primaryKey" json:"id"`
	UserID    uint            `gorm:"not null;index" json:"user_id"`
	WalletID  uint            `gorm:"not null" json:"wallet_id"`
	Type      TransactionType `gorm:"not null" json:"type"`
	Amount    float64         `gorm:"not null" json:"amount"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
	DeletedAt gorm.DeletedAt  `gorm:"index" json:"-"`
}
