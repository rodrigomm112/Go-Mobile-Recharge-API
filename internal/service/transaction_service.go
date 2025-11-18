package service

import (
	"go-mobile-recharge-api/internal/domain"
	"go-mobile-recharge-api/internal/repository"
)

type TransactionService interface {
	GetHistory(userID uint) ([]domain.Transaction, error)
}

type transactionService struct {
	transactionRepo repository.TransactionRepository
}

func NewTransactionService(transactionRepo repository.TransactionRepository) TransactionService {
	return &transactionService{
		transactionRepo: transactionRepo,
	}
}

func (s *transactionService) GetHistory(userID uint) ([]domain.Transaction, error) {
	return s.transactionRepo.FindByUserID(userID)
}
