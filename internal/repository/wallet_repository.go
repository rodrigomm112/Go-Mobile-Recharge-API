package repository

import (
	"go-mobile-recharge-api/internal/domain"

	"gorm.io/gorm"
)

type WalletRepository interface {
	Create(wallet *domain.Wallet) error
	FindByUserID(userID uint) (*domain.Wallet, error)
	Update(wallet *domain.Wallet) error
	UpdateBalance(walletID uint, amount float64) error
}

type walletRepository struct {
	db *gorm.DB
}

func NewWalletRepository(db *gorm.DB) WalletRepository {
	return &walletRepository{db: db}
}

func (r *walletRepository) Create(wallet *domain.Wallet) error {
	return r.db.Create(wallet).Error
}

func (r *walletRepository) FindByUserID(userID uint) (*domain.Wallet, error) {
	var wallet domain.Wallet
	err := r.db.Where("user_id = ?", userID).First(&wallet).Error
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}

func (r *walletRepository) Update(wallet *domain.Wallet) error {
	return r.db.Save(wallet).Error
}

func (r *walletRepository) UpdateBalance(walletID uint, amount float64) error {
	return r.db.Model(&domain.Wallet{}).Where("id = ?", walletID).Update("balance", amount).Error
}
