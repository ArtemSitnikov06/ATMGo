package dtos

import "github.com/google/uuid"

type TransactionDTO struct {
	Id        uuid.UUID
	Amount    float64
	AccountId uuid.UUID
	Operation string
}
