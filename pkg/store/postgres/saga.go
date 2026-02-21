package postgres

import (
	"context"
	"database/sql"
	"errors"
	"log"

	"github.com/Akmyrat03/hotel_reservation/pkg/saga"
)

type SagaRepository struct{}

func NewSagaRepository() *SagaRepository {
	return &SagaRepository{}
}

func (sr SagaRepository) Persist(ctx context.Context, tx *sql.Tx, ss saga.SagaState) error {
	qr := `INSERT INTO sagastate (id, version, type, payload, current_step, step_status, saga_status) 
	VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := tx.ExecContext(ctx, qr, ss.ID, ss.Version, ss.Type, ss.Payload, ss.CurrentStep, ss.StepStatus, ss.SagaStatus)
	if err != nil {
		return err
	}

	return nil
}

func (sr SagaRepository) QueryByID(ctx context.Context, tx *sql.Tx, ID string) (*saga.SagaState, error) {
	var ss saga.SagaState
	row := tx.QueryRowContext(ctx, "SELECT id, version, type, payload, current_step, step_status, saga_status FROM sagastate WHERE id=$1", ID)
	err := row.Scan(&ss.ID, &ss.Version, &ss.Type, &ss.Payload, &ss.CurrentStep, &ss.StepStatus, &ss.SagaStatus)
	if err != nil || errors.Is(err, sql.ErrNoRows) {
		log.Printf("failed to fetch saga state %v", err)
		return nil, err
	}

	return &ss, nil
}

func (sr SagaRepository) Update(ctx context.Context, tx *sql.Tx, ss saga.SagaState) error {
	qr := `UPDATE sagastate SET version = $1, payload = $2, current_step = $3, step_status = $4, saga_status = $5 WHERE id = $6`

	_, err := tx.ExecContext(ctx, qr, ss.Version, ss.Payload, ss.CurrentStep, ss.StepStatus, ss.SagaStatus, ss.ID)
	if err != nil {
		return err
	}

	return nil
}
