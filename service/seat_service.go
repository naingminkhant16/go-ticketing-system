package service

import (
	"context"
	"fmt"
	"strings"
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

func (ss *SeatService) GetSeatMap(eventDayId string, userId string) (*entity.SeatMap, error) {
	seats, err := ss.repo.GetByEventDayId(eventDayId)
	if err != nil {
		return nil, apperror.InternalServer("failed to get seats")
	}

	var heldByMe []entity.HeldSeat

	// auth user hold_id
	authHoldId := ss.redis.Get(context.Background(), helper.GetActiveHoldKey(eventDayId, userId)).Val()

	// held seats key, value with TTL and expire time
	heldSeatsRaw := ss.redis.Eval(context.Background(), scripts.ActiveHeldSeatsScript, []string{}, helper.GetSeatPrefix(eventDayId)+"*").Val()
	heldSeats := make([]entity.HeldSeat, 0, len(heldSeatsRaw.([]any)))

	for _, hs := range heldSeatsRaw.([]any) {
		fields := hs.([]any)

		seat := entity.HeldSeat{
			Key:      fields[0].(string),
			HoldId:   fields[1].(string),
			TTL:      fields[2].(int64),
			ExpireAt: fields[3].(int64),
		}
		if seat.HoldId == authHoldId {
			heldByMe = append(heldByMe, seat)
		}
		heldSeats = append(heldSeats, seat)
	}

	soldCount := 0
	var seatMapSeats []entity.SeatMapSeat
	for _, s := range seats {
		if s.Status == entity.Sold {
			soldCount++
		}
		status := s.Status.String()
		var seatMapHold = &entity.SeatMapHold{}

		for _, hs := range heldSeats {
			// current seat is held in redis
			if strings.Contains(hs.Key, s.ID.String()) {
				status = "held_by_other"
				seatMapHold.ExpiresAt = hs.ExpireAt
				seatMapHold.RemainingSeconds = hs.TTL

				// this seat is held by me
				if hs.HoldId == authHoldId {
					status = "held_by_me"
					seatMapHold.HoldId = hs.HoldId
				}
			}
		}

		ss := entity.SeatMapSeat{
			SeatId:     s.ID.String(),
			SeatNumber: s.SeatNumber,
			Section:    s.Section,
			Column:     s.ColumnNumber,
			Row:        s.RowNumber,
			SeatType:   s.SeatType.String(),
			Price:      s.Price,
			Status:     status,
			Hold:       seatMapHold,
		}
		seatMapSeats = append(seatMapSeats, ss)
	}

	seatMap := &entity.SeatMap{
		EventDayId: eventDayId,
		ServerTime: time.Now().String(),
		AuthUserId: userId,
		Summary: entity.SeatMapSummary{
			Total:       len(seats),
			Available:   len(seats) - len(heldSeats),
			HeldByMe:    len(heldByMe),
			HeldByOther: len(heldSeats) - len(heldByMe),
			Sold:        soldCount,
		},
		Seats: seatMapSeats,
	}

	return seatMap, nil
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

	//TODO: fire WebSocket event of seat held
	return result, nil
}
