package service

import (
	"testing"
	"ticketing-system/entity"
	"ticketing-system/entity/dto"
)

func TestCreateReturnsErrorWhenCoverImageIsMissing(t *testing.T) {
	svc := &EventService{}

	input := &dto.EventCreateDto{
		Name:        "Launch Event",
		Description: "A test event",
		Location:    "Yangon",
		LocationURL: "https://example.com",
		StartDate:   "2026-07-21",
		EndDate:     "2026-07-21",
		AvailableAt: "2026-07-21",
		Organizer:   "Organizer",
		IssueCenter: "Center",
		EventDays:   []string{"2026-07-21"},
	}

	event, err := svc.Create(input)
	if err == nil {
		t.Fatal("expected an error when cover image is missing")
	}
	if event != nil {
		t.Fatal("expected no event to be created")
	}
}

func TestBuildEventDaysCreatesIndependentSeatsPerDay(t *testing.T) {
	input := &dto.EventCreateDto{
		NumberOfRows: 1,
		NumberOfCols: 1,
		SeatPrice:    100,
		EventDays:    []string{"2026-07-21", "2026-07-22"},
	}

	eventDays := buildEventDays(input)
	if len(eventDays) != 2 {
		t.Fatalf("expected 2 event days, got %d", len(eventDays))
	}
	if len(eventDays[0].Seats) != 1 || len(eventDays[1].Seats) != 1 {
		t.Fatalf("expected one seat per event day, got %d and %d", len(eventDays[0].Seats), len(eventDays[1].Seats))
	}
	if &eventDays[0].Seats[0] == &eventDays[1].Seats[0] {
		t.Fatal("expected seats to be distinct for each event day")
	}
	if _, ok := interface{}(eventDays[0].Seats[0]).(entity.Seat); !ok {
		t.Fatal("expected seat values to be stored as seat entities")
	}
}

func TestBuildSeatsUsesLetterBasedRowNumbers(t *testing.T) {
	input := &dto.EventCreateDto{
		NumberOfRows: 2,
		NumberOfCols: 2,
		SeatPrice:    100,
	}

	seats := buildSeats(input)
	if len(seats) != 4 {
		t.Fatalf("expected 4 seats, got %d", len(seats))
	}
	if seats[0].SeatNumber != "A1" || seats[1].SeatNumber != "A2" || seats[2].SeatNumber != "B1" || seats[3].SeatNumber != "B2" {
		t.Fatalf("expected seat labels in order A1, A2, B1, B2, got %q, %q, %q, %q", seats[0].SeatNumber, seats[1].SeatNumber, seats[2].SeatNumber, seats[3].SeatNumber)
	}
}
