package dtos

type TransferDTO struct {
	AccFrom string  `json:"acc_from"`
	AccTo   string  `json:"acc_to"`
	Amount  float64 `json:"amount"`
}
