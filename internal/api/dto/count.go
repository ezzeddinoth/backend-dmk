package dto

type Count struct {
	ID     int   `json:"id" binding:"required"`
	Amount int64 `json:"amount" binding:"required"`
}
