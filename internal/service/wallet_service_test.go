package service

import (
	"errors"
	"go-mobile-recharge-api/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

// Mock WalletRepository
type MockWalletRepository struct {
	mock.Mock
}

func (m *MockWalletRepository) Create(wallet *domain.Wallet) error {
	args := m.Called(wallet)
	return args.Error(0)
}

func (m *MockWalletRepository) FindByUserID(userID uint) (*domain.Wallet, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Wallet), args.Error(1)
}

func (m *MockWalletRepository) Update(wallet *domain.Wallet) error {
	args := m.Called(wallet)
	return args.Error(0)
}

func (m *MockWalletRepository) UpdateBalance(walletID uint, amount float64) error {
	args := m.Called(walletID, amount)
	return args.Error(0)
}

// Mock TransactionRepository
type MockTransactionRepository struct {
	mock.Mock
}

func (m *MockTransactionRepository) Create(transaction *domain.Transaction) error {
	args := m.Called(transaction)
	return args.Error(0)
}

func (m *MockTransactionRepository) FindByUserID(userID uint) ([]domain.Transaction, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.Transaction), args.Error(1)
}

// Mock DB
type MockDB struct {
	mock.Mock
}

func (m *MockDB) Transaction(fc func(tx *gorm.DB) error, opts ...*gorm.TxOptions) error {
	// Simply execute the function without actual transaction
	return fc(nil)
}

func TestWalletService_GetBalance(t *testing.T) {
	mockWalletRepo := new(MockWalletRepository)
	mockTransactionRepo := new(MockTransactionRepository)

	service := &walletService{
		walletRepo:      mockWalletRepo,
		transactionRepo: mockTransactionRepo,
		db:              nil,
	}

	t.Run("Success", func(t *testing.T) {
		userID := uint(1)
		expectedBalance := 100.0

		wallet := &domain.Wallet{
			ID:      1,
			UserID:  userID,
			Balance: expectedBalance,
		}

		mockWalletRepo.On("FindByUserID", userID).Return(wallet, nil).Once()

		balance, err := service.GetBalance(userID)

		assert.NoError(t, err)
		assert.Equal(t, expectedBalance, balance)
		mockWalletRepo.AssertExpectations(t)
	})

	t.Run("Wallet not found", func(t *testing.T) {
		userID := uint(2)

		mockWalletRepo.On("FindByUserID", userID).Return(nil, gorm.ErrRecordNotFound).Once()

		balance, err := service.GetBalance(userID)

		assert.Error(t, err)
		assert.Equal(t, 0.0, balance)
		mockWalletRepo.AssertExpectations(t)
	})
}

func TestWalletService_Consume(t *testing.T) {
	t.Run("Insufficient balance", func(t *testing.T) {
		mockWalletRepo := new(MockWalletRepository)
		mockTransactionRepo := new(MockTransactionRepository)
		mockDB := &mockDBWrapper{}

		service := &walletService{
			walletRepo:      mockWalletRepo,
			transactionRepo: mockTransactionRepo,
			db:              mockDB.db,
		}

		userID := uint(1)
		amount := 150.0

		wallet := &domain.Wallet{
			ID:      1,
			UserID:  userID,
			Balance: 100.0,
		}

		mockWalletRepo.On("FindByUserID", userID).Return(wallet, nil).Once()

		err := service.Consume(userID, amount)

		assert.Error(t, err)
		assert.Equal(t, "insufficient balance", err.Error())
		mockWalletRepo.AssertExpectations(t)
	})
}

// Helper to wrap mock DB
type mockDBWrapper struct {
	db *gorm.DB
}

func init() {
	// This is just for test compilation, won't actually use real DB
}
