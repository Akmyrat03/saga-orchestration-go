package model

import (
	"strings"
	"time"

	"github.com/Akmyrat03/hotel_reservation/pkg/jsonmap"
	"github.com/Akmyrat03/hotel_reservation/pkg/store/postgres"
	"github.com/google/uuid"
)

type Payment struct {
	ID           uuid.UUID `json:"reservationId"`
	CreationTime time.Time `json:"creationTime"`
	GuestID      int       `json:"guestId"`
	PaymentDue   int       `json:"paymentDue"`
	CreditCardNO string    `json:"creditCardNo"`
	Type         string    `json:"type"`
}

// PaymentStatus simulate the payment status
func (p Payment) PaymentStatus() PaymentStatus {
	if p.Type == "" || p.CreditCardNO == "" {
		return PaymentStatusFailed
	}

	var status PaymentStatus
	if p.Type == postgres.RequestEventType {
		if strings.HasSuffix(p.CreditCardNO, "9999") { //FIXME: demo purpose
			status = PaymentStatusFailed
		} else {
			status = PaymentStatusRequested
		}
	} else {
		status = PaymentStatusCancelled
	}

	return status
}

type PaymentStatus string

const (
	PaymentStatusRequested = "REQUESTED"
	PaymentStatusCancelled = "CANCELLED"
	PaymentStatusFailed    = "FAILED"
	PaymentStatusCompleted = "COMPLETED"
)

func (status PaymentStatus) ToJSONMap() jsonmap.JSONMap {
	return jsonmap.JSONMap{"status": string(status)}
}

type PaymentEvent struct {
	EventID   string
	MsgID     string
	Timestamp time.Time
	Payload   Payment
}
