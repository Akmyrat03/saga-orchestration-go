package model

import "github.com/google/uuid"

type ReservationStatus string

const (
	ReservationStatusPending   = "PENDING"
	ReservationStatusSucceed   = "SUCCEED"
	ReservationStatusFailed    = "FAILED"
	ReservationStatusCancelled = "CANCELLED"
	ReservationStatusRefund    = "REFUND"
)

type Reservation struct {
	ID           uuid.UUID         `json:"reservationId"`
	HotelID      int64             `json:"hotelId"`
	RoomID       int64             `json:"roomId"`
	StartDate    string            `json:"startDate"`
	EndDate      string            `json:"endDate"`
	Status       ReservationStatus `json:"status"`
	GuestID      int64             `json:"guestId"`
	PaymentDue   int64             `json:"paymentDue"`
	CreditCardNo string            `json:"creditCardNo"`
}

func NewReservation(HotelID, RoomID, GuestID, PaymentDue int64, StartDate, EndDate, CreditCardNo string) *Reservation {
	return &Reservation{
		ID:           uuid.New(),
		HotelID:      HotelID,
		RoomID:       RoomID,
		StartDate:    StartDate,
		EndDate:      EndDate,
		Status:       ReservationStatusPending,
		GuestID:      GuestID,
		PaymentDue:   PaymentDue,
		CreditCardNo: CreditCardNo,
	}
}

type ReservationCmd struct {
	HotelID      int64  `json:"hotelId"`
	RoomID       int64  `json:"roomId"`
	StartDate    string `json:"startDate"`
	EndDate      string `json:"endDate"`
	GuestID      int64  `json:"guestId"`
	PaymentDue   int64  `json:"paymentDue"`
	CreditCardNo string `json:"creditCardNo"`
}
