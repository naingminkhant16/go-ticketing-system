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

// GetSeatMap return seat map (from redis + db)
func (ss *SeatService) GetSeatMap(eventDayId string, userId string) (*entity.SeatMap, error) {
	ctx := context.Background()
	seatPrefix := helper.GetSeatPrefix(eventDayId)

	seats, err := ss.repo.GetByEventDayId(eventDayId)
	if err != nil {
		return nil, apperror.InternalServer("failed to get seats")
	}

	// get auth user hold_id
	authHoldId := ss.redis.Get(ctx, helper.GetActiveHoldKey(eventDayId, userId)).Val()

	// get held seats key, value with TTL and expire time
	heldSeatsRaw := ss.redis.Eval(
		ctx,
		scripts.ActiveHeldSeatsScript,
		[]string{},
		seatPrefix+"*",
	).Val()

	var heldByMeCount = 0
	heldSeats := make(map[string]entity.HeldSeat, len(heldSeatsRaw.([]any)))

	// convert raw redis fields into struct
	for _, hs := range heldSeatsRaw.([]any) {
		fields := hs.([]any)

		seat := entity.HeldSeat{
			Key:      fields[0].(string),
			HoldId:   fields[1].(string),
			TTL:      fields[2].(int64),
			ExpireAt: fields[3].(int64),
		}

		if seat.HoldId == authHoldId {
			heldByMeCount++
		}

		seatID := strings.TrimSuffix(strings.TrimPrefix(
			seat.Key,
			seatPrefix,
		), ":hold")
		fmt.Println("Held Seat ID: " + seatID)
		heldSeats[seatID] = seat
	}

	soldCount := 0
	seatMapSeats := make([]entity.SeatMapSeat, 0, len(seats))

	for _, s := range seats {
		if s.Status == entity.Sold {
			soldCount++
		}

		status := s.Status.String()
		var seatMapHold *entity.SeatMapHold

		if hs, exists := heldSeats[s.ID.String()]; exists {
			// current seat is held in redis
			status = "held_by_other"
			seatMapHold = &entity.SeatMapHold{
				ExpiresAt:        hs.ExpireAt,
				RemainingSeconds: hs.TTL,
			}

			// this seat is held by me
			if hs.HoldId == authHoldId {
				status = "held_by_me"
				seatMapHold.HoldId = &hs.HoldId
			}
		}

		seatMapSeats = append(seatMapSeats, entity.SeatMapSeat{
			SeatId:     s.ID.String(),
			SeatNumber: strings.TrimSpace(s.SeatNumber),
			Section:    s.Section,
			Column:     s.ColumnNumber,
			Row:        s.RowNumber,
			SeatType:   s.SeatType.String(),
			Price:      s.Price,
			Status:     status,
			Hold:       seatMapHold,
		})
	}

	return &entity.SeatMap{
		EventDayId: eventDayId,
		ServerTime: time.Now().String(),
		AuthUserId: userId,
		Summary: entity.SeatMapSummary{
			Total:       len(seats),
			Available:   len(seats) - len(heldSeats),
			HeldByMe:    heldByMeCount,
			HeldByOther: len(heldSeats) - heldByMeCount,
			Sold:        soldCount,
		},
		Seats: seatMapSeats,
	}, nil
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

	const holdTTL = 5 * time.Minute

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
