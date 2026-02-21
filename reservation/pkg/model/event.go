package model

import (
	"time"

	"github.com/Akmyrat03/hotel_reservation/pkg/saga"
)

type Event[T Payload] struct {
	EventID   string
	MsgID     string
	Timestamp time.Time
	Payload   T
}

type Payload interface {
	SagaStepStatus() saga.SagaStepStatus
}

type (
	SagaResponsePayload struct {
		Status string `json:"status"`
	}
)

func (r SagaResponsePayload) SagaStepStatus() saga.SagaStepStatus {
	switch r.Status {
	// Hotel responses
	case BookingStatusBooked:
		return saga.SagaStepStatusSucceeded
	case BookingStatusRejected:
		return saga.SagaStepStatusFailed
	case BookingStatusCancelled:
		return saga.SagaStepStatusCompensated

	// Payment responses
	case PaymentStatusRequested, PaymentStatusCompleted:
		return saga.SagaStepStatusSucceeded
	case PaymentStatusFailed:
		return saga.SagaStepStatusFailed
	}

	return ""
}

type (
	BookingStatus string
)

const (
	BookingStatusBooked    = "BOOKED"
	BookingStatusRejected  = "REJECTED"
	BookingStatusCancelled = "CANCELLED"
)

// payment events
type (
	PaymentStatus string
)

// PaymentStatus type.
const (
	PaymentStatusRequested = "REQUESTED"
	PaymentStatusCancelled = "CANCELLED"
	PaymentStatusFailed    = "FAILED"
	PaymentStatusCompleted = "COMPLETED"
)
