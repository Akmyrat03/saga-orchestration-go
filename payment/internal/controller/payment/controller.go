package payment

import (
	"context"
	"database/sql"

	"github.com/Akmyrat03/hotel_reservation/payment/pkg/model"
	"github.com/Akmyrat03/hotel_reservation/pkg/store/postgres"
)

type eventLogger interface {
	IsConsumed(ctx context.Context, tx *sql.Tx, eventID string) bool
	Consume(ctx context.Context, tx *sql.Tx, eventID string) error
}

type repository interface {
	Add(ctx context.Context, tx *sql.Tx, p model.Payment) error
}

type ingester interface {
	Ingest(ctx context.Context) (chan model.PaymentEvent, error)
}

type Controller struct {
	repository  repository
	eventLogger eventLogger
	store       *postgres.Store
	ingester    ingester
}

func New(repository repository, eventLogger eventLogger, store *postgres.Store, ingester ingester) *Controller {
	return &Controller{
		repository:  repository,
		eventLogger: eventLogger,
		store:       store,
		ingester:    ingester,
	}
}

func (c *Controller) StartIngestion(ctx context.Context) error {
	ch, err := c.ingester.Ingest(ctx)
	if err != nil {
		return err
	}

	for e := range ch {
		c.store.Transact(ctx, func(tx *sql.Tx) (interface{}, error) {
			if c.eventLogger.IsConsumed(ctx, tx, e.EventID) {
				return nil, nil
			}

			if err := c.repository.Add(ctx, tx, e.Payload); err != nil {
				return nil, err
			}

			status := e.Payload.PaymentStatus()

			outboxEvent := postgres.NewEvent(e.MsgID, "payment", "PaymentUpdated", status.ToJSONMap())

			if err := outboxEvent.Persist(ctx, tx); err != nil {
				return nil, err
			}

			// consume the event
			if err := c.eventLogger.Consume(ctx, tx, e.EventID); err != nil {
				return nil, err
			}
			return status, nil
		})
	}

	return nil
}
