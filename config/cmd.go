package main

import (
	"fullATM/internal/handlers"
	"fullATM/internal/infrastructure"
	"fullATM/internal/models"
	"fullATM/internal/services"
	"github.com/gin-gonic/gin"
)

func main() {
	infrastructure.InitDB()

	err := infrastructure.DB.AutoMigrate(
		&models.User{},
		&models.Account{},
		&models.Transaction{},
	)
	if err != nil {
		panic("Failed to auto-migrate: " + err.Error())
	}

	userRepo := infrastructure.NewUserRepository(infrastructure.DB)
	userService := services.NewUserService(userRepo)
	accRepo := infrastructure.NewAccountRepository(infrastructure.DB)
	trnRepo := infrastructure.NewTransactionRepository(infrastructure.DB)
	accService := services.NewAccountService(accRepo, userRepo, trnRepo, infrastructure.DB)
	trnService := services.NewTransactionService(trnRepo)

	r := gin.Default()

	userHandler := handlers.NewUserHandler(userService)
	userHandler.RegisterRoutes(r)
	accHandler := handlers.NewAccountHandler(accService)
	accHandler.RegisterRoutes(r)
	trnHandler := handlers.NewTransactionHandler(trnService)
	trnHandler.RegisterRoutes(r)

	r.Run("localhost:8080")

}
