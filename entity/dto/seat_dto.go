package dto

type HoldSeatDto struct {
	SeatIds []string `json:"seat_ids" binding:"required"`
}
