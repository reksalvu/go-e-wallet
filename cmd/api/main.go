package main

import (
	"context"
	"go-e-wallet/config"
	"go-e-wallet/internal/db"
	"go-e-wallet/internal/handler"
	"go-e-wallet/internal/infrastructure/database"
	"go-e-wallet/internal/infrastructure/repository"
	"go-e-wallet/internal/middleware"
	"go-e-wallet/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	ctx := context.Background()
	r := gin.Default()

	cfg := config.Load()
	dbPointer := database.NewDB(cfg.DatabaseUser, cfg.DatabasePassword, cfg.DatabaseHost, cfg.DatabasePort, cfg.DatabaseName)
	txManager := db.NewTxManager(dbPointer)

	// Dependency Injection
	userRepository := repository.NewUserRepository()
	authService := service.NewAuthService(txManager, userRepository, cfg.JWTSecret)
	authHandler := handler.NewAuthHandler(authService)

	walletRepository := repository.NewWalletRepository()
	transactionRepository := repository.NewTransactionRepository()
	walletService := service.NewWalletService(txManager, walletRepository, transactionRepository, userRepository)
	walletHandler := handler.NewWalletHandler(walletService)

	// Initialize webhook processor for concurrent webhook processing
	webhookProcessor := service.NewWebhookProcessor(walletService)
	webhookProcessor.Start(ctx, 5) // 5 concurrent workers for webhook processing
	defer webhookProcessor.Close()

	walletHandlerConcurrent := handler.NewWalletHandlerConcurrent(walletService, webhookProcessor)

	r.POST("/api/v1/auth/register", authHandler.Register)
	r.POST("/api/v1/auth/login", authHandler.Login)

	protected := r.Group("/api")
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		// Auth Endpoints
		protected.GET("/v1/me", authHandler.GetProfile)

		// Wallet Endpoints
		protected.GET("/v1/wallet", walletHandler.GetBalance)
		protected.GET("/v1/wallet/transactions", walletHandler.GetTransactions)
		protected.GET("/v1/wallet/dashboard", walletHandler.GetDashboard)
		protected.POST("/v1/wallet/topup", walletHandler.CreateTopup)
		protected.POST("/v1/wallet/transfer/internal", walletHandler.TransferInternal)
		protected.POST("/v1/wallet/transfer/external", walletHandler.TransferExternal)
		protected.POST("/v1/webhook/payment", walletHandlerConcurrent.HandlePaymentWebhookAsync)
	}

	r.Run(":3000")
}
