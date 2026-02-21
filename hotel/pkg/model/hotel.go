package model

import (
	"time"

	"github.com/Akmyrat03/hotel_reservation/pkg/jsonmap"
)

type RoomID int32

type HotelID int32

type RoomBookingEvent struct {
	EventID   string       `json:"eventId"`
	MsgID     string       `json:"msgId"`
	Timestamp time.Time    `json:"timestamp"`
	Payload   EventPayload `json:"payload"`
}

type EventPayload struct {
	HotelID   HotelID `json:"hotelId"`
	RoomID    RoomID  `json:"roomId"`
	StartDate string  `json:"startDate"`
	EndDate   string  `json:"endDate"`
	Name      string  `json:"name"`
	Type      string  `json:"type"`
}

type BookingStatus string

const (
	BookingStatusBooked    = "BOOKED"
	BookingStatusRejected  = "REJECTED"
	BookingStatusCancelled = "CANCELLED"
)

func (status BookingStatus) ToJSONMap() jsonmap.JSONMap {
	return jsonmap.JSONMap{"status": string(status)}
}
