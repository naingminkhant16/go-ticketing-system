package repository

import (
	"ticketing-system/entity"

	"gorm.io/gorm"
)

type EventRepository struct {
	BaseRepository[entity.Event]
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{
		BaseRepository: BaseRepository[entity.Event]{db: db},
	}
}

func (repo *EventRepository) GetWithRelations(withSeats bool, limit int, offset int) ([]entity.Event, error) {
	var events []entity.Event
	var result *gorm.DB

	if withSeats {
		// preload EventDays and Seats
		result = repo.db.Preload("EventDays.Seats").Limit(limit).Offset(offset).Order("created_at desc").Find(&events)
		return events, result.Error
	}

	result = repo.db.Preload("EventDays", func(db *gorm.DB) *gorm.DB {
		return db.Omit("Seats")
	}).Limit(limit).Offset(offset).Find(&events)

	return events, result.Error
}

func (repo *EventRepository) GetDetailsWithRelations(id string, withSeats bool) (*entity.Event, error) {
	var event *entity.Event
	var result *gorm.DB

	if withSeats {
		// preload EventDays and Seats
		result = repo.db.Preload("EventDays.Seats").First(&event, "id = ?", id)
		return event, result.Error
	}

	result = repo.db.Preload("EventDays", func(db *gorm.DB) *gorm.DB {
		return db.Omit("Seats")
	}).First(&event, "id = ?", id)

	return event, result.Error
}
