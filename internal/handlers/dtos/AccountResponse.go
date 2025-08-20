package dtos

import "github.com/google/uuid"

type AccountResponse struct {
	ID        uuid.UUID `json:"id"`
	UserLogin string    `json:"user_login"`
	Balance   float64   `json:"balance"`
}
