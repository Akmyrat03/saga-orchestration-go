package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/Akmyrat03/hotel_reservation/reservation/pkg/model"
	amqp "github.com/rabbitmq/amqp091-go"
)

// Ingester defines a RabbitMQ ingester.
type Ingester[T model.Payload] struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	queue   string
}

// NewIngester creates a new RabbitMQ ingester.
func NewIngester[T model.Payload](addr string, queue string) (*Ingester[T], error) {
	conn, err := amqp.Dial(addr)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	return &Ingester[T]{
		conn:    conn,
		channel: ch,
		queue:   queue,
	}, nil
}

// Ingest starts ingestion from RabbitMQ and returns a channel containing model.Event events
func (i *Ingester[T]) Ingest(ctx context.Context) (chan model.Event[T], error) {
	msgs, err := i.channel.Consume(
		i.queue, // queue name
		"",      // consumer tag
		true,    // auto-ack
		false,   // exclusive
		false,   // no-local
		false,   // no-wait
		nil,     // args
	)
	if err != nil {
		return nil, err
	}

	ch := make(chan model.Event[T], 1)
	go func() {
		defer i.channel.Close()
		defer i.conn.Close()

		for {
			select {
			case <-ctx.Done():
				close(ch)
				return
			case msg, ok := <-msgs:
				if !ok {
					close(ch)
					return
				}

				var payload T
				if err := json.Unmarshal(msg.Body, &payload); err != nil {
					log.Println("Unmarshal error: " + err.Error())
					continue
				}

				// Helper to extract value from potentially JSON-encoded header
				extractHeader := func(headerName string) string {
					val, ok := msg.Headers[headerName]
					if !ok {
						return ""
					}

					// Try to parse as string
					if s, ok := val.(string); ok {
						// If it looks like JSON, try to unmarshal
						if len(s) > 0 && s[0] == '{' {
							var m map[string]interface{}
							if err := json.Unmarshal([]byte(s), &m); err == nil {
								if payload, ok := m["payload"].(string); ok {
									return payload
								}
							}
						}
						return s
					}

					// Try to parse as map
					if m, ok := val.(map[string]interface{}); ok {
						if payload, ok := m["payload"].(string); ok {
							return payload
						}
					}

					return fmt.Sprintf("%v", val)
				}

				eventId := extractHeader("id")
				sagaId := extractHeader("sagaId")

				// For the Orchestrator (Reservation), we primarily care about the sagaId
				// to correlate the response back to the correct state machine.
				msgId := sagaId
				if msgId == "" {
					msgId = msg.CorrelationId
				}

				ch <- model.Event[T]{
					EventID:   eventId,
					MsgID:     msgId,
					Timestamp: time.Now(),
					Payload:   payload,
				}
			}
		}
	}()
	return ch, nil
}
