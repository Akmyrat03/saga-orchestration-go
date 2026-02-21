package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/Akmyrat03/hotel_reservation/pkg/jsonmap"
	"github.com/google/uuid"
)

type EventType string

const (
	RequestEventType = "REQUEST"
	CancelEventType  = "CANCEL"
)

type OutboxEvent struct {
	ID            uuid.UUID
	Timestamp     time.Time
	AggregateID   string
	AggregateType string
	Type          string
	Payload       jsonmap.JSONMap
}

func NewEvent(aggregateID, aggregateType, eventType string, payload jsonmap.JSONMap) OutboxEvent {
	return OutboxEvent{
		ID:            uuid.New(),
		Timestamp:     time.Now(),
		AggregateID:   aggregateID,
		AggregateType: aggregateType,
		Type:          eventType,
		Payload:       payload,
	}
}

func (oe *OutboxEvent) Persist(ctx context.Context, tx *sql.Tx) error {
	q := "INSERT INTO outboxevent(id, timestamp, aggregatetype, aggregateid, type, payload) VALUES ($1,$2,$3,$4,$5,$6)"
	if _, err := tx.ExecContext(ctx, q, oe.ID, oe.Timestamp, oe.AggregateType, oe.AggregateID, oe.Type, oe.Payload); err != nil {
		return err
	}

	return nil
}
