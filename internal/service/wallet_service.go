package service

import (
	"errors"
	"go-mobile-recharge-api/internal/domain"
	"go-mobile-recharge-api/internal/repository"

	"gorm.io/gorm"
)

type WalletService interface {
	Recharge(userID uint, amount float64) error
	Consume(userID uint, amount float64) error
	GetBalance(userID uint) (float64, error)
}

type walletService struct {
	walletRepo      repository.WalletRepository
	transactionRepo repository.TransactionRepository
	db              *gorm.DB
}

func NewWalletService(walletRepo repository.WalletRepository, transactionRepo repository.TransactionRepository, db *gorm.DB) WalletService {
	return &walletService{
		walletRepo:      walletRepo,
		transactionRepo: transactionRepo,
		db:              db,
	}
}

func (s *walletService) Recharge(userID uint, amount float64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// Find wallet
		wallet, err := s.walletRepo.FindByUserID(userID)
		if err != nil {
			return err
		}

		// Update balance
		wallet.Balance += amount
		if err := s.walletRepo.Update(wallet); err != nil {
			return err
		}

		// Create transaction record
		transaction := &domain.Transaction{
			UserID:   userID,
			WalletID: wallet.ID,
			Type:     domain.TransactionTypeRecharge,
			Amount:   amount,
		}

		if err := s.transactionRepo.Create(transaction); err != nil {
			return err
		}

		return nil
	})
}

func (s *walletService) Consume(userID uint, amount float64) error {
	return s.db.Transaction(func(tx *gorm.DB) error {
		// Find wallet
		wallet, err := s.walletRepo.FindByUserID(userID)
		if err != nil {
			return err
		}

		// Check if balance is sufficient
		if wallet.Balance < amount {
			return errors.New("insufficient balance")
		}

		// Update balance
		wallet.Balance -= amount
		if err := s.walletRepo.Update(wallet); err != nil {
			return err
		}

		// Create transaction record
		transaction := &domain.Transaction{
			UserID:   userID,
			WalletID: wallet.ID,
			Type:     domain.TransactionTypeConsume,
			Amount:   amount,
		}

		if err := s.transactionRepo.Create(transaction); err != nil {
			return err
		}

		return nil
	})
}

func (s *walletService) GetBalance(userID uint) (float64, error) {
	wallet, err := s.walletRepo.FindByUserID(userID)
	if err != nil {
		return 0, err
	}
	return wallet.Balance, nil
}
