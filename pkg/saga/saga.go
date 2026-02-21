package saga

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Akmyrat03/hotel_reservation/pkg/jsonmap"
	"github.com/google/uuid"
)

type Repository interface {
	Persist(ctx context.Context, tx *sql.Tx, ss SagaState) error
	QueryByID(ctx context.Context, tx *sql.Tx, ID string) (*SagaState, error)
	Update(ctx context.Context, tx *sql.Tx, ss SagaState) error
}

type SagaState struct {
	ID          uuid.UUID
	Version     int64
	Type        string
	Payload     jsonmap.JSONMap
	CurrentStep SagaStepStatus
	StepStatus  jsonmap.JSONMap
	SagaStatus  SagaStatus
}

func NewSaga(sagaType string, payload jsonmap.JSONMap, currentStep SagaStepStatus) SagaState {
	return SagaState{
		ID:          uuid.New(),
		Version:     1,
		Type:        sagaType,
		Payload:     payload,
		CurrentStep: currentStep,
		StepStatus:  jsonmap.JSONMap{string(currentStep): SagaStepStatusStarted},
		SagaStatus:  SagaStatusStarted,
	}
}

func (s *SagaState) NextSagaStatus() {
	ss := map[string]bool{}

	for _, v := range s.StepStatus {
		ss[fmt.Sprintf("%v", v)] = true
	}

	if ss[SagaStepStatusSucceeded] && len(ss) == 1 {
		s.SagaStatus = SagaStatusCompleted
	} else if (ss[SagaStepStatusStarted] && len(ss) == 1) || (ss[SagaStepStatusSucceeded] && ss[SagaStepStatusStarted] && len(ss) == 2) {
		s.SagaStatus = SagaStatusStarted
	} else if !ss[SagaStepStatusCompensating] {
		s.SagaStatus = SagaStatusAborted
	} else {
		s.SagaStatus = SagaStatusAborting
	}
}

func (s *SagaState) IncrementVersion() {
	s.Version++
}

type SagaStepStatus string

const (
	SagaStepStatusStarted      = "STARTED"
	SagaStepStatusFailed       = "FAILED"
	SagaStepStatusSucceeded    = "SUCCEEDED"
	SagaStepStatusCompensating = "COMPENSATING"
	SagaStepStatusCompensated  = "COMPENSATED"
)

type SagaStatus string

const (
	SagaStatusStarted   = "STARTED"
	SagaStatusAborting  = "ABORTING"
	SagaStatusAborted   = "ABORTED"
	SagaStatusCompleted = "COMPLETED"
)

func NextSagaStep(steps []SagaStepStatus, currentStep SagaStepStatus) SagaStepStatus {
	if currentStep == "" {
		return steps[0]
	}

	curr := -1
	for i := 0; i < len(steps); i++ {
		if steps[i] == currentStep {
			curr = i
			break
		}
	}

	if curr == -1 || curr+1 == len(steps) {
		return ""
	}

	return steps[curr+1]
}

func PrevSagaStep(steps []SagaStepStatus, currentStep SagaStepStatus) SagaStepStatus {
	curr := -1

	for i := 0; i < len(steps); i++ {
		if steps[i] == currentStep {
			curr = i
			break
		}
	}

	if curr == -1 || curr-1 == -1 {
		return ""
	}

	return steps[curr-1]
}
