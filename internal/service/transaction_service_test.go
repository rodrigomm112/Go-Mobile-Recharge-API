package service

import (
	"go-mobile-recharge-api/internal/domain"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestTransactionService_GetHistory(t *testing.T) {
	mockTransactionRepo := new(MockTransactionRepository)

	service := &transactionService{
		transactionRepo: mockTransactionRepo,
	}

	t.Run("Success with transactions", func(t *testing.T) {
		userID := uint(1)
		expectedTransactions := []domain.Transaction{
			{
				ID:        1,
				UserID:    userID,
				WalletID:  1,
				Type:      domain.TransactionTypeRecharge,
				Amount:    100.0,
				CreatedAt: time.Now(),
			},
			{
				ID:        2,
				UserID:    userID,
				WalletID:  1,
				Type:      domain.TransactionTypeConsume,
				Amount:    50.0,
				CreatedAt: time.Now(),
			},
		}

		mockTransactionRepo.On("FindByUserID", userID).Return(expectedTransactions, nil).Once()

		transactions, err := service.GetHistory(userID)

		assert.NoError(t, err)
		assert.Len(t, transactions, 2)
		assert.Equal(t, expectedTransactions[0].Type, transactions[0].Type)
		assert.Equal(t, expectedTransactions[1].Type, transactions[1].Type)
		mockTransactionRepo.AssertExpectations(t)
	})

	t.Run("Success with empty history", func(t *testing.T) {
		userID := uint(2)
		expectedTransactions := []domain.Transaction{}

		mockTransactionRepo.On("FindByUserID", userID).Return(expectedTransactions, nil).Once()

		transactions, err := service.GetHistory(userID)

		assert.NoError(t, err)
		assert.Len(t, transactions, 0)
		mockTransactionRepo.AssertExpectations(t)
	})

	t.Run("Repository error", func(t *testing.T) {
		userID := uint(3)

		mockTransactionRepo.On("FindByUserID", userID).Return(nil, assert.AnError).Once()

		transactions, err := service.GetHistory(userID)

		assert.Error(t, err)
		assert.Nil(t, transactions)
		mockTransactionRepo.AssertExpectations(t)
	})
}
