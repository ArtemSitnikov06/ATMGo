package handlers

import (
	"errors"
	"fullATM/internal/handlers/dtos"
	"fullATM/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"net/http"
	"strings"
)

type AccountHandler struct {
	serviceAccount services.IAccountService
}

func NewAccountHandler(serviceAccount services.IAccountService) *AccountHandler {
	return &AccountHandler{serviceAccount: serviceAccount}
}

func (h *AccountHandler) RegisterRoutes(r *gin.Engine) {
	accounts := r.Group("/accounts")
	{
		accounts.POST("/", h.CreateAccount)
		accounts.GET("/:id", h.GetAccountById)
		accounts.POST("/deposit", h.Deposit)
		accounts.POST("/withdraw", h.Withdraw)
		accounts.POST("/transfer", h.Transfer)
		accounts.GET("/all/:login", h.GetAccountsByLogin)
		accounts.GET("/", h.GetAllAccounts)
	}
}

func (h *AccountHandler) CreateAccount(c *gin.Context) {
	var accDto dtos.AccountCreateDTO

	err := c.ShouldBindJSON(&accDto)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}

	acc, err1 := h.serviceAccount.CreateAccount(accDto.UserLogin)
	if err1 != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err1.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":     "account created",
		"account_id": acc.ID})

}

func (h *AccountHandler) GetAccountById(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid UUID format"})
		return
	}

	account, err1 := h.serviceAccount.GetAccount(id)
	if err1 != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err1.Error()})
		return
	}

	accountDto := dtos.AccountResponse{
		ID:        account.ID,
		UserLogin: account.UserLogin,
		Balance:   account.Balance,
	}

	c.JSON(200, accountDto)

}

func (h *AccountHandler) Deposit(c *gin.Context) {
	var depositDto dtos.OperationDTO

	if err1 := c.ShouldBindJSON(&depositDto); err1 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid json"})
		return
	}

	id, err := uuid.Parse(depositDto.Id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid UUID format"})
		return
	}

	if err2 := h.serviceAccount.Deposit(depositDto.Amount, id); err2 != nil {
		switch {
		case errors.Is(err2, gorm.ErrRecordNotFound):
			c.JSON(404, gin.H{"error": err2.Error()})
		case strings.Contains(err2.Error(), "amount must be > 0"):
			c.JSON(400, gin.H{"error": err2.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": err2.Error()})
		}
		return
	}

	c.JSON(200, gin.H{
		"status":     "success",
		"amount":     depositDto.Amount,
		"account_id": depositDto.Id,
	})
}

func (h *AccountHandler) Withdraw(c *gin.Context) {
	var operationDTO dtos.OperationDTO

	if err := c.ShouldBindJSON(&operationDTO); err != nil {
		c.JSON(400, gin.H{"error": "invalid json"})
		return
	}

	id, err1 := uuid.Parse(operationDTO.Id)
	if err1 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid UUID format"})
		return
	}

	if err2 := h.serviceAccount.Withdraw(operationDTO.Amount, id); err2 != nil {
		switch {
		case errors.Is(err2, gorm.ErrRecordNotFound):
			c.JSON(404, gin.H{"error": err2.Error()})
		case strings.Contains(err2.Error(), "not enough money to withdraw"):
			c.JSON(400, gin.H{"error": err2.Error()})
		default:
			c.JSON(500, gin.H{"error": err2.Error()})
		}
		return

	}
	c.JSON(200, gin.H{
		"status":     "success",
		"amount":     operationDTO.Amount,
		"account_id": operationDTO.Id,
	})
}

func (h *AccountHandler) Transfer(c *gin.Context) {
	var transferDTO dtos.TransferDTO

	if err := c.ShouldBindJSON(&transferDTO); err != nil {
		c.JSON(400, gin.H{"error": "invalid input json"})
		return
	}

	idTo, err := uuid.Parse(transferDTO.AccTo)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid UUID format"})
		return
	}
	idFrom, err1 := uuid.Parse(transferDTO.AccFrom)
	if err1 != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid UUID format"})
		return
	}

	if err2 := h.serviceAccount.Transfer(idFrom, idTo, transferDTO.Amount); err2 != nil {
		switch {
		case errors.Is(err2, gorm.ErrRecordNotFound):
			c.JSON(404, gin.H{"error": err2.Error()})
		case strings.Contains(err2.Error(), "Failed to get one of user"):
			c.JSON(404, gin.H{"error": err2.Error()})
		case strings.Contains(err2.Error(), "amount must be > 0") || strings.Contains(err2.Error(), "not enough money on first account to tranfer"):
			c.JSON(400, gin.H{"error": err2.Error()})
		default:
			c.JSON(500, gin.H{"error": err2.Error()})
		}
		return

	}

	c.JSON(200, gin.H{
		"id_from": transferDTO.AccFrom,
		"id_to":   transferDTO.AccTo,
		"amount":  transferDTO.Amount,
		"status":  "succes",
	})

}

func (h *AccountHandler) GetAccountsByLogin(c *gin.Context) {
	login := c.Param("login")
	accounts, err := h.serviceAccount.GetAccountsByLogin(login)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, accounts)
}

func (h *AccountHandler) GetAllAccounts(c *gin.Context) {
	accounts, err := h.serviceAccount.GetAllAccounts()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, accounts)
}
