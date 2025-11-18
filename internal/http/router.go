package http

import (
	"go-mobile-recharge-api/internal/auth"
	"go-mobile-recharge-api/internal/http/handlers"
	"go-mobile-recharge-api/pkg/logger"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type Router struct {
	authHandler        *handlers.AuthHandler
	walletHandler      *handlers.WalletHandler
	transactionHandler *handlers.TransactionHandler
}

func NewRouter(
	authHandler *handlers.AuthHandler,
	walletHandler *handlers.WalletHandler,
	transactionHandler *handlers.TransactionHandler,
) *Router {
	return &Router{
		authHandler:        authHandler,
		walletHandler:      walletHandler,
		transactionHandler: transactionHandler,
	}
}

func (r *Router) Setup() *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(LoggerMiddleware())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Auth routes
	authRoutes := router.Group("/auth")
	{
		authRoutes.POST("/register", r.authHandler.Register)
		authRoutes.POST("/login", r.authHandler.Login)
	}

	// Protected routes
	protected := router.Group("/")
	protected.Use(AuthMiddleware())
	{
		// Wallet routes
		walletRoutes := protected.Group("/wallet")
		{
			walletRoutes.POST("/recharge", r.walletHandler.Recharge)
			walletRoutes.POST("/consume", r.walletHandler.Consume)
			walletRoutes.GET("/balance", r.walletHandler.GetBalance)
		}

		// Transaction routes
		protected.GET("/transactions", r.transactionHandler.GetHistory)
	}

	return router
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization header required"})
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid authorization header"})
			c.Abort()
			return
		}

		claims, err := auth.ValidateToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
			c.Abort()
			return
		}

		c.Set("userID", claims.UserID)
		c.Next()
	}
}

func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		duration := time.Since(start)
		logger.LogRequest(method, path, duration)
	}
}
