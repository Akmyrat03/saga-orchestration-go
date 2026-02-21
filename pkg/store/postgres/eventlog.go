package postgres

import (
	"context"
	"database/sql"
	"log"
	"time"
)

type EventLog struct {
	EventID  string
	IssuedOn time.Time
}

type EventLogs struct {
}

func NewEventLogs() *EventLogs {
	return &EventLogs{}
}

func (el EventLogs) IsConsumed(ctx context.Context, tx *sql.Tx, eventID string) bool {
	var consumed bool

	row := tx.QueryRowContext(ctx, "SELECT count(event_id)=1 FROM eventlog WHERE event_id=$1", eventID)
	if err := row.Scan(&consumed); err == nil && consumed {
		log.Printf("Event %s already consumed", eventID)

		return true
	}

	return false
}

func (el EventLogs) Consume(ctx context.Context, tx *sql.Tx, eventID string) error {
	// consume the event
	_, err := tx.ExecContext(ctx, "INSERT INTO eventlog(event_id, issued_on) VALUES ($1,$2)", eventID, time.Now())
	return err
}
