package entity

import (
	"strings"

	"github.com/google/uuid"
)

type SeatType string

const (
	Regular SeatType = "regular"
	VIP     SeatType = "vip"
	Premium SeatType = "premium"
)

func (t SeatType) String() string {
	return strings.TrimSpace(string(t))
}

type SeatStatus string

const (
	Available SeatStatus = "available"
	Reserved  SeatStatus = "reserved"
	Sold      SeatStatus = "sold"
	Blocked   SeatStatus = "blocked"
)

func (s SeatStatus) String() string {
	return strings.TrimSpace(string(s))
}

type Seat struct {
	Base
	EventDayId   uuid.UUID  `json:"event_day_id"`
	SeatNumber   string     `gorm:"type:char(100);not null" json:"seat_number"`
	Section      string     `gorm:"type:varchar(50);default:null" json:"section"`
	ColumnNumber string     `gorm:"type:varchar(50);default:null" json:"column_number"`
	RowNumber    string     `gorm:"type:varchar(50);default:null" json:"row_number"`
	SeatType     SeatType   `gorm:"type:char(20);default:null" json:"seat_type"`
	Price        float32    `gorm:"type:float;not null" json:"price"`
	Status       SeatStatus `gorm:"type:char(20);default:'available'" json:"status"`
	Version      uint       `gorm:"type:int;default:0" json:"version"`
	ReservedBy   uuid.UUID  `gorm:"type:char(36);default:null" json:"reserved_by"`
	BookingID    uuid.UUID  `gorm:"type:char(36);default:null" json:"booking_id"`
}

type SeatMap struct {
	EventDayId string         `json:"event_day_id"`
	ServerTime string         `json:"server_time"`
	AuthUserId string         `json:"auth_user_id"`
	Summary    SeatMapSummary `json:"summary"`
	Seats      []SeatMapSeat  `json:"seats"`
}
type SeatMapSummary struct {
	Total       int `json:"total"`
	Available   int `json:"available"`
	HeldByMe    int `json:"held_by_me"`
	HeldByOther int `json:"held_by_other"`
	Sold        int `json:"sold"`
}
type SeatMapSeat struct {
	SeatId     string       `json:"seat_id"`
	SeatNumber string       `json:"seat_number"`
	Section    string       `json:"section"`
	Column     string       `json:"column"`
	Row        string       `json:"row"`
	SeatType   string       `json:"seat_type"`
	Price      float32      `json:"price"`
	Status     string       `json:"status"`
	Hold       *SeatMapHold `json:"hold"`
}
type SeatMapHold struct {
	HoldId           *string `json:"hold_id"`
	ExpiresAt        int64   `json:"expires_at"`
	RemainingSeconds int64   `json:"remaining_seconds"`
}

type HeldSeat struct {
	Key      string
	HoldId   string
	TTL      int64
	ExpireAt int64
}
