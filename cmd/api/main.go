package main

import (
	"go-mobile-recharge-api/internal/db"
	"go-mobile-recharge-api/internal/http"
	"go-mobile-recharge-api/internal/http/handlers"
	"go-mobile-recharge-api/internal/repository"
	"go-mobile-recharge-api/internal/service"
	"go-mobile-recharge-api/pkg/logger"
	"os"
)

func main() {
	logger.Info("Starting Mobile Recharge API...")

	// Initialize database
	database, err := db.NewDatabase()
	if err != nil {
		logger.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(database)
	walletRepo := repository.NewWalletRepository(database)
	transactionRepo := repository.NewTransactionRepository(database)

	// Initialize services
	authService := service.NewAuthService(userRepo, walletRepo)
	walletService := service.NewWalletService(walletRepo, transactionRepo, database)
	transactionService := service.NewTransactionService(transactionRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	walletHandler := handlers.NewWalletHandler(walletService)
	transactionHandler := handlers.NewTransactionHandler(transactionService)

	// Setup router
	router := http.NewRouter(authHandler, walletHandler, transactionHandler)
	engine := router.Setup()

	// Get port from environment
	port := getEnv("PORT", "8080")

	logger.Infof("Server starting on port %s", port)
	if err := engine.Run(":" + port); err != nil {
		logger.Fatalf("Failed to start server: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
