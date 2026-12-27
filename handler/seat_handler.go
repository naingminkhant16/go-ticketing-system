package handler

import (
	"net/http"
	"ticketing-system/common/response"
	"ticketing-system/entity/dto"
	"ticketing-system/service"

	"github.com/gin-gonic/gin"
)

type SeatHandler struct {
	seatService *service.SeatService
}

func NewSeatHandler(seatService *service.SeatService) *SeatHandler {
	return &SeatHandler{seatService: seatService}
}

// GetSeatMap get initial seat map, combined seat info from both Postgres and Redis
func (h SeatHandler) GetSeatMap(ctx *gin.Context) {
	eventDayId := ctx.Param("eventDayId")
	userID := ctx.GetString("user_id")

	seatMap, err := h.seatService.GetSeatMap(eventDayId, userID)

	if err != nil {
		response.NotFound(ctx)
		return
	}
	response.Success(ctx, "seat list", seatMap)
}

// TODO: implements these
// add 3 keys to Redis
// fire WebSocket event of seat held
// example response
//	{
//		"success": true,
//		"data": {
//		"hold_id": "hold_abc123",
//			"event_id": 100,
//			"seat_ids": ["A1", "A2"],
//	"expires_at": "2026-12-15T22:00:00Z",
//	"expires_in": 600
//				}
//	}

func (h SeatHandler) HoldSeat(ctx *gin.Context) {
	var holdSeatDto dto.HoldSeatDto
	if err := ctx.ShouldBind(&holdSeatDto); err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	eventDayId := ctx.Param("eventDayId")
	userID := ctx.GetString("user_id")

	holdId, err := h.seatService.HoldSeat(holdSeatDto.SeatIds, eventDayId, userID)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}
	response.Success(ctx, "seat hold", gin.H{"hold_id": holdId})
}
