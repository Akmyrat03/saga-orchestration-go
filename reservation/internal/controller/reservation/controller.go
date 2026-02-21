package reservation

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/Akmyrat03/hotel_reservation/pkg/saga"
	"github.com/Akmyrat03/hotel_reservation/pkg/store/postgres"
	"github.com/Akmyrat03/hotel_reservation/reservation/pkg/model"
)

const roomReservationSaga = "room-reservation"

const (
	roomBookingStep = "room-booking"
	paymentStep     = "payment"
)

type eventLogger interface {
	IsConsumed(ctx context.Context, tx *sql.Tx, eventID string) bool
	Consume(ctx context.Context, tx *sql.Tx, eventID string) error
}

var sagaSteps = []saga.SagaStepStatus{roomBookingStep, paymentStep}

type repository interface {
	Add(ctx context.Context, tx *sql.Tx, r *model.Reservation) error
	UpdateStatus(ctx context.Context, tx *sql.Tx, ID string, status model.ReservationStatus) error
}

type responseIngester interface {
	Ingest(ctx context.Context) (chan model.Event[model.SagaResponsePayload], error)
}

type Controller struct {
	store          *postgres.Store
	repository     repository
	sagaRepository saga.Repository
	ingester       responseIngester
	eventLogger    eventLogger
}

func New(store *postgres.Store, repository repository, sagaRepository saga.Repository, ingester responseIngester, eventLogger eventLogger) *Controller {
	return &Controller{
		store:          store,
		repository:     repository,
		sagaRepository: sagaRepository,
		ingester:       ingester,
		eventLogger:    eventLogger,
	}
}

func (c *Controller) PostReservation(ctx context.Context, cmd model.ReservationCmd) (*model.Reservation, error) {
	r := model.NewReservation(cmd.HotelID, cmd.RoomID, cmd.GuestID, cmd.PaymentDue, cmd.StartDate, cmd.EndDate, cmd.CreditCardNo)

	_, err := c.store.Transact(ctx, func(tx *sql.Tx) (interface{}, error) {
		if err := c.repository.Add(ctx, tx, r); err != nil {
			return nil, err
		}

		payload := r.ToJSONMap()

		currStep := saga.NextSagaStep(sagaSteps, "")

		sagaState := saga.NewSaga(roomReservationSaga, payload, currStep)

		if err := c.sagaRepository.Persist(ctx, tx, sagaState); err != nil {
			return nil, err
		}

		outboxEvent := postgres.NewEvent(sagaState.ID.String(), string(currStep), postgres.RequestEventType, payload)

		if err := outboxEvent.Persist(ctx, tx); err != nil {
			return nil, err
		}

		log.Printf("Started Saga for reservationID %s sagaID %s", r.ID, sagaState.ID)

		return r, nil
	})
	if err != nil {
		return nil, err
	}

	return r, nil
}

func (c *Controller) StartBookingIngestion(ctx context.Context) error {
	ch, err := c.ingester.Ingest(ctx)
	if err != nil {
		return err
	}

	for e := range ch {
		log.Printf("On RoomBookingEvent  key %s eventID %s payload %v", e.MsgID, e.EventID, e.Payload)
		if _, err := c.onStepEvent(ctx, e.MsgID, e.EventID, e.Payload.SagaStepStatus()); err != nil {
			log.Printf("Failed to process message key %s eventID %s: %v", e.MsgID, e.EventID, err)
		}
	}

	return nil
}

func (c *Controller) onStepEvent(ctx context.Context, msgID string, eventID string, sagaStepStatus saga.SagaStepStatus) (interface{}, error) {
	return c.store.Transact(ctx, func(tx *sql.Tx) (interface{}, error) {
		// 1. check if already processed event
		if c.eventLogger.IsConsumed(ctx, tx, eventID) {
			return nil, nil
		}

		// 2. find the saga
		state, err := c.sagaRepository.QueryByID(ctx, tx, msgID)
		if err != nil {
			//log.Printf("failed to fetch saga state %v", err)
			return nil, nil
		}

		// 3. update sagaStepStatus.update existing
		state.StepStatus[string(state.CurrentStep)] = sagaStepStatus

		// 4. Check current sagaStep Status and decide
		if sagaStepStatus == saga.SagaStepStatusSucceeded {
			if err := advance(ctx, tx, state); err != nil {
				return nil, err
			}
		} else if sagaStepStatus == saga.SagaStepStatusFailed || sagaStepStatus == saga.SagaStepStatusCompensated {
			if err := goBack(ctx, tx, state); err != nil {
				return nil, err
			}
		}

		// change sagaStatus
		state.NextSagaStatus()

		// FIXME: use optimistic locking => change version
		// FIXME: use sequence for versioning
		state.IncrementVersion()

		// Saga Update
		if err := c.sagaRepository.Update(ctx, tx, *state); err != nil {
			return nil, err
		}

		// update reservation status
		if err := c.updateReservationStatus(tx, *state, ctx); err != nil {
			return nil, err
		}

		// mark as consumed
		err2 := c.eventLogger.Consume(ctx, tx, eventID)

		return nil, err2
	})
}

func advance(ctx context.Context, tx *sql.Tx, state *saga.SagaState) error {
	nextState := saga.NextSagaStep(sagaSteps, state.CurrentStep)
	if nextState == "" {
		state.CurrentStep = ""
	} else {
		state.StepStatus[string(nextState)] = saga.SagaStepStatusStarted
		state.CurrentStep = nextState

		outboxEvent := postgres.NewEvent(state.ID.String(), string(nextState), postgres.RequestEventType, state.Payload)

		if err := outboxEvent.Persist(ctx, tx); err != nil {
			return err
		}
	}

	return nil
}

func goBack(ctx context.Context, tx *sql.Tx, state *saga.SagaState) error {
	prevState := saga.PrevSagaStep(sagaSteps, state.CurrentStep)
	if prevState == "" {
		state.CurrentStep = ""
	} else {
		state.StepStatus[string(prevState)] = saga.SagaStepStatusCompensating
		state.CurrentStep = prevState

		payload := state.Payload

		payload["type"] = postgres.CancelEventType

		outboxEvent := postgres.NewEvent(state.ID.String(), string(prevState), postgres.CancelEventType, state.Payload)
		if err := outboxEvent.Persist(ctx, tx); err != nil {
			return err
		}
	}

	return nil
}

func (c *Controller) updateReservationStatus(tx *sql.Tx, state saga.SagaState, ctx context.Context) error {
	reservationID := fmt.Sprintf("%v", state.Payload["reservationId"])
	if state.SagaStatus == saga.SagaStatusCompleted {
		return c.repository.UpdateStatus(ctx, tx, reservationID, model.ReservationStatusSucceed)
	} else if state.SagaStatus == saga.SagaStatusAborted {
		return c.repository.UpdateStatus(ctx, tx, reservationID, model.ReservationStatusFailed)
	}

	return nil
}
