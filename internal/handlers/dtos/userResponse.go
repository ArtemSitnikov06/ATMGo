package dtos

type UserResponse struct {
	Login     string `json:"login"`
	Gender    string `json:"gender"`
	HairColor string `json:"hair_color"`
}
