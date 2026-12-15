package service

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"strconv"
	"strings"
	apperror "ticketing-system/common/error"
	"ticketing-system/entity"
	"ticketing-system/entity/dto"
	"ticketing-system/repository"
	"ticketing-system/service/storage"
	"time"
)

type EventService struct {
	eventRepository *repository.EventRepository
	s3Service       *storage.S3
}

func NewEventService(eventRepository *repository.EventRepository, s3 *storage.S3) *EventService {
	return &EventService{eventRepository: eventRepository, s3Service: s3}
}

func (es *EventService) GetAllEvents(withSeats string, page int, limit int) ([]entity.Event, error) {
	log.Printf("GetAllEvents withSeats: %v", withSeats)
	ws := strings.Trim(withSeats, " ") == "true"
	events, err := es.eventRepository.GetWithRelations(ws, limit, pageToOffset(page, limit))

	if err != nil {
		log.Printf("Couldn't get all events: %v\n", err)
		return nil, apperror.BadRequest("Failed to get all events")
	}

	// convert images' key to presigned url
	for _, event := range events {
		purl, err := es.s3Service.GetPresignedURL(context.Background(), event.CoverImage, 1*time.Hour)
		if err != nil {
			log.Printf("Couldn't get presigned URL for %s: %v\n", event.CoverImage, err)
			continue
		}
		event.CoverImage = purl
	}

	return events, nil
}
func pageToOffset(page int, limit int) int {
	return (page - 1) * limit
}
func (es *EventService) Create(dto *dto.EventCreateDto) (*entity.Event, error) {
	if dto == nil {
		return nil, apperror.BadRequest("event payload is required")
	}
	if dto.CoverImage == nil {
		return nil, apperror.BadRequest("cover image is required")
	}

	startDate, _ := time.Parse("2006-01-02", dto.StartDate)
	endDate, _ := time.Parse("2006-01-02", dto.EndDate)
	availableAt, _ := time.Parse("2006-01-02", dto.AvailableAt)

	// event days
	eventDays := buildEventDays(dto)

	key := fmt.Sprintf("%d_%s", time.Now().UnixNano(), filepath.Base(dto.CoverImage.Filename))

	file, err := dto.CoverImage.Open()
	if err != nil {
		log.Println(err)
		return nil, apperror.BadRequest("failed to open cover image")
	}
	defer file.Close()

	// upload cover photo file to s3
	key, err = es.s3Service.Upload(context.Background(), key, file)

	if err != nil {
		log.Println("Failed to upload file to S3 : ", err)
		return nil, err
	}

	// event
	event := entity.Event{
		Name:           dto.Name,
		Description:    dto.Description,
		Location:       dto.Location,
		LocationURL:    dto.LocationURL,
		StartDate:      &startDate,
		EndDate:        &endDate,
		AvailableAt:    &availableAt,
		Organizer:      dto.Organizer,
		CoverImage:     key,
		IssueCenter:    dto.IssueCenter,
		TotalSeats:     0,
		AvailableSeats: 0,
		EventDays:      eventDays,
	}

	e, err := es.eventRepository.Save(event)
	if err != nil {
		log.Println("Failed to create event", e)
		return nil, err
	}

	return e, nil
}

func (es *EventService) GetById(id string) (*entity.Event, error) {
	event, err := es.eventRepository.GetDetailsWithRelations(id, true)
	if err != nil {
		return nil, apperror.NotFound("event not found")
	}

	// convert key to presigned url
	purl, err := es.s3Service.GetPresignedURL(context.Background(), event.CoverImage, 1*time.Hour)

	if err != nil {
		log.Println(err)
		return nil, apperror.BadRequest("failed to get presigned url")
	}
	event.CoverImage = purl

	return event, nil
}

func buildEventDays(dto *dto.EventCreateDto) []entity.EventDay {
	var eventDays []entity.EventDay
	for _, e := range dto.EventDays {
		date, _ := time.Parse("2006-01-02", e)
		eventDays = append(eventDays, entity.EventDay{
			Date:  &date,
			Seats: buildSeats(dto),
		})
	}
	return eventDays
}

func buildSeats(dto *dto.EventCreateDto) []entity.Seat {
	var seats []entity.Seat
	for i := 1; i <= dto.NumberOfRows; i++ {
		rowLabel := rowLabel(i)
		for j := 1; j <= dto.NumberOfCols; j++ {
			seats = append(seats, entity.Seat{
				SeatNumber:   fmt.Sprintf("%s%d", rowLabel, j),
				ColumnNumber: strconv.Itoa(j),
				RowNumber:    rowLabel,
				SeatType:     entity.Regular,
				Price:        dto.SeatPrice,
			})
		}
	}
	return seats
}

func rowLabel(index int) string {
	if index <= 0 {
		return ""
	}
	letters := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	if index <= len(letters) {
		return string(letters[index-1])
	}
	return ""
}
