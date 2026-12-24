package service

import (
	"context"
	"fmt"
	apperror "ticketing-system/common/error"
	"ticketing-system/common/helper"
	"ticketing-system/config/redis/scripts"
	"ticketing-system/entity"
	"ticketing-system/repository"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type SeatService struct {
	repo  *repository.SeatRepository
	redis *redis.Client
}

func NewSeatService(repo *repository.SeatRepository, redis *redis.Client) *SeatService {
	return &SeatService{repo: repo, redis: redis}
}

func (ss *SeatService) GetSeatMap(eventDayId string) ([]entity.Seat, error) {
	seats, err := ss.repo.GetByEventDayId(eventDayId)

	if err != nil {
		return nil, apperror.InternalServer("failed to get seats")
	}
	return seats, nil
}

// HoldSeat
// Redis key examples and values
// Seat-to-hold Individual seat locks
// event_day:{100}:seat:A1:hold -> hold_id
// event_day:{100}:seat:B1:hold -> hold_id
// Hold-to-seats mapping
// event_day:{100}:hold:{hold_id}:seats -> seat ids
// User-to-hold
// event_day:{100}:user:{user_id}:active_hold -> hold_id
func (ss *SeatService) HoldSeat(seatIds []string, eventDayId string, userId string) (string, error) {

	if len(seatIds) == 0 {
		return "", fmt.Errorf("at least one seat is required")
	}

	if eventDayId == "" || userId == "" {
		return "", fmt.Errorf("event day and user ID are required")
	}

	// Validate provided seat ids
	if !ss.repo.CheckSeatExistsInEventDay(seatIds, eventDayId) {
		return "", fmt.Errorf("some seat %s is not exists in event day", seatIds)
	}

	const holdTTL = 3 * time.Minute

	// Generate a candidate hold ID.
	// Lua will reuse an existing active hold if one exists.
	proposedHoldID := uuid.NewString()

	activeHoldKey := helper.GetActiveHoldKey(eventDayId, userId)

	seatPrefix := helper.GetSeatPrefix(eventDayId)

	// build Lua arguments.
	args := []any{
		proposedHoldID,
		eventDayId,
		int(holdTTL.Seconds()),
		seatPrefix,
	}

	// append seat ids to args
	for _, seatID := range seatIds {
		args = append(args, seatID)
	}

	// execute atomic Lua script
	result, err := ss.redis.Eval(
		context.Background(),
		scripts.HoldSeatScript,
		[]string{activeHoldKey},
		args...,
	).Text()

	if err != nil {
		fmt.Println(err)
		return "", fmt.Errorf("failed to hold seats: %w", err)
	}

	return result, nil
}
