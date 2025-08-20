package models

import "github.com/google/uuid"

type Transaction struct {
	ID            uuid.UUID `gorm:"primaryKey"`
	AccountID     uuid.UUID
	Account       Account `gorm:"foreignKey:AccountID;references:ID"`
	Amount        float64
	TypeOperation Operation
}

type Operation string

const (
	Withdraw Operation = "Withdraw"
	Deposit            = "Deposit"
)
