package dtos

import (
	"fullATM/internal/models"
	"github.com/google/uuid"
)

type AccountDTO struct {
	ID                 uuid.UUID
	UserLogin          string
	Balance            float64
	User               models.User
	HistoryTransaction []*models.Transaction
}
