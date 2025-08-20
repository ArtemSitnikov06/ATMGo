package dtos

import "fullATM/internal/models"

type UserCreateDTO struct {
	Login     string           `json:"login"`
	Name      string           `json:"name"`
	Age       int              `json:"age"`
	Gender    models.Gender    `json:"gender"`
	HairColor models.HairColor `json:"hair_color"`
}
