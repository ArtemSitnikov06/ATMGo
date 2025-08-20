package handlers

import (
	"fullATM/internal/models"
	"fullATM/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"net/http"
)

type TransactionHandler struct {
	trnService services.ITransactionService
}

func NewTransactionHandler(trnService services.ITransactionService) *TransactionHandler {
	return &TransactionHandler{trnService: trnService}
}

func (t *TransactionHandler) RegisterRoutes(r *gin.Engine) {
	transactions := r.Group("/transactions")
	{
		transactions.GET("/", t.GetAllFiltered)
	}
}

func (t *TransactionHandler) GetAllFiltered(c *gin.Context) {
	idStr := c.Query("account_id")
	var id uuid.UUID
	var err error

	if idStr != "" {
		id, err = uuid.Parse(idStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid UUID format"})
			return
		}
	}

	typeOperation := c.Query("type_operation")

	transactions, err := t.trnService.GetAllFiltered(id, models.Operation(typeOperation))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, transactions)
}
