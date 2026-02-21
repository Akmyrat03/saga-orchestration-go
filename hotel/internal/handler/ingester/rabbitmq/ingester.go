package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/Akmyrat03/hotel_reservation/hotel/pkg/model"
	amqp "github.com/rabbitmq/amqp091-go"
)

// Ingester defines a RabbitMQ ingester.
type Ingester struct {
	conn    *amqp.Connection
	channel *amqp.Channel
	queue   string
}

// NewIngester creates a new RabbitMQ ingester.
// Note: In RabbitMQ, we connect to a Queue rather than a Topic.
func NewIngester(addr string, queue string) (*Ingester, error) {
	conn, err := amqp.Dial(addr)
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	return &Ingester{
		conn:    conn,
		channel: ch,
		queue:   queue,
	}, nil
}

// Ingest starts ingestion from RabbitMQ and returns a channel containing room booking events
func (i *Ingester) Ingest(ctx context.Context) (chan model.RoomBookingEvent, error) {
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

	ch := make(chan model.RoomBookingEvent, 1)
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

				log.Printf("Received message from RabbitMQ. RoutingKey: %s, Headers: %+v", msg.RoutingKey, msg.Headers)

				var payload model.EventPayload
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
				eventType := extractHeader("eventType")
				payload.Type = eventType

				msgId := sagaId
				if msgId == "" {
					msgId = msg.CorrelationId
				}
				if msgId == "" {
					msgId = msg.RoutingKey
				}

				ch <- model.RoomBookingEvent{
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
