package repository

import (
	"context"
	"errors"
	"fmt"
	"ticketing-system/config/redis"
	"ticketing-system/entity"

	goredis "github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type SeatRepository struct {
	BaseRepository[entity.Seat]
}

func NewSeatRepository(db *gorm.DB) *SeatRepository {
	return &SeatRepository{
		BaseRepository: BaseRepository[entity.Seat]{db: db},
	}
}
func (repo *SeatRepository) CheckSeatExistsInEventDay(seatIds []string, eventDayId string) bool {
	var count int64
	if err := repo.db.Model(&entity.Seat{}).Where("id IN ?", seatIds).Where("status = ?", entity.Available).Where("event_day_id = ?", eventDayId).Count(&count).Error; err != nil {
		return false
	}

	return count == int64(len(seatIds))
}

func (repo *SeatRepository) GetByEventDayId(eventDayId string) ([]entity.Seat, error) {
	var seats []entity.Seat
	var result *gorm.DB

	result = repo.db.Model(&entity.Seat{}).Where("event_day_id = ?", eventDayId).Order("seat_number asc").Find(&seats)

	val, err := redis.Client.Get(context.Background(), "my-key").Result()
	// Redis key : hold_id = user_id + event_day_id
	// Redis value : { seat_id, seat_no, seat_status }
	// event_day:{event_day_id}:hold_id:

	// User Hold Seat A1 A2 A3
	// Task 1 - reflect seat map
	// Task 2 - checkout
	// event_id:{event_id}:user_id:{user_id}:seat:A1 => {seat_id, seat_no}
	// A1 -> {event day id , user id}  -> 180s

	if errors.Is(err, goredis.Nil) {
		fmt.Println("Redis Key not found")
	} else {
		fmt.Println(val)
	}

	return seats, result.Error
}
