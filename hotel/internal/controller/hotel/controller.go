package hotel

import (
	"context"
	"database/sql"
	"log"

	"github.com/Akmyrat03/hotel_reservation/hotel/pkg/model"
	"github.com/Akmyrat03/hotel_reservation/pkg/store/postgres"
)

type roomBookingIngest interface {
	Ingest(ctx context.Context) (chan model.RoomBookingEvent, error)
}

type eventLogger interface {
	IsConsumed(ctx context.Context, tx *sql.Tx, eventID string) bool
	Consume(ctx context.Context, tx *sql.Tx, eventID string) error
}

type repository interface {
	IsRoomAvailable(ctx context.Context, tx *sql.Tx, roomID model.RoomID) (bool, error)
	BookRoom(ctx context.Context, tx *sql.Tx, roomID model.RoomID) error
	ReleaseRoom(ctx context.Context, tx *sql.Tx, roomID model.RoomID) error
}

type Controller struct {
	ingester    roomBookingIngest
	store       *postgres.Store
	eventLogger eventLogger
	repository  repository
}

func New(ingester roomBookingIngest, store *postgres.Store, eventLogger eventLogger, repository repository) *Controller {
	return &Controller{
		ingester:    ingester,
		store:       store,
		eventLogger: eventLogger,
		repository:  repository,
	}
}

func (c *Controller) StartIngestion(ctx context.Context) error {
	ch, err := c.ingester.Ingest(ctx)
	if err != nil {
		return err
	}

	for e := range ch {
		log.Printf("on RoomBookingEvent: %d eventType: %s payload: %v", e.Payload.RoomID, e.Payload.Type, e)
		if _, err := c.onEvent(ctx, e); err != nil {
			log.Printf("Failed to process message key %s eventID %s: %v", e.MsgID, e.EventID, err)
		}
	}

	return nil
}

func (c *Controller) onEvent(ctx context.Context, e model.RoomBookingEvent) (interface{}, error) {
	return c.store.Transact(ctx, func(tx *sql.Tx) (interface{}, error) {
		if c.eventLogger.IsConsumed(ctx, tx, e.EventID) {
			return nil, nil
		}

		status, _ := c.handle(ctx, tx, e)

		outboxEvent := postgres.NewEvent(e.MsgID, "room-booking", "RoomUpdated", status.ToJSONMap())

		if err := outboxEvent.Persist(ctx, tx); err != nil {
			return nil, err
		}

		if err := c.eventLogger.Consume(ctx, tx, e.EventID); err != nil {
			return nil, err
		}

		return status, nil
	})
}

func (c *Controller) handle(ctx context.Context, tx *sql.Tx, e model.RoomBookingEvent) (model.BookingStatus, error) {
	available, err := c.repository.IsRoomAvailable(ctx, tx, e.Payload.RoomID)
	if err != nil {
		return model.BookingStatusRejected, err
	}

	var status model.BookingStatus

	if e.Payload.Type == postgres.RequestEventType {
		status = model.BookingStatusRejected

		if available {
			if err := c.repository.BookRoom(ctx, tx, e.Payload.RoomID); err == nil {
				status = model.BookingStatusBooked
			}
		}
	} else {
		status = model.BookingStatusCancelled
		if err := c.repository.ReleaseRoom(ctx, tx, e.Payload.RoomID); err != nil {
			status = model.BookingStatusRejected
		}
	}

	return status, nil
}
