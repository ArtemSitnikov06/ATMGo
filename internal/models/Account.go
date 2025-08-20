package models

import (
	"github.com/google/uuid"
)

type Account struct {
	ID                 uuid.UUID `gorm:"primaryKey"`
	UserLogin          string
	Balance            float64
	User               User           `gorm:"foreignKey:UserLogin;references:Login"`
	HistoryTransaction []*Transaction `gorm:"foreignKey:AccountID"`
}
