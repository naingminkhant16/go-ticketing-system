package repository

import (
	"ticketing-system/entity"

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

	// TODO : only select necessary cols
	result = repo.db.Model(&entity.Seat{}).Where("event_day_id = ?", eventDayId).Order("seat_number asc").Find(&seats)

	return seats, result.Error
}
