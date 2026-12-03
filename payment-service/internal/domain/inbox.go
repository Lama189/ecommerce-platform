package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

type ProcessedCommand struct {
	CommandID   uuid.UUID
	SagaID      uuid.UUID
	CommandName string
	CreatedAt   time.Time
}

func NewProcessedCommand(commandID, sagaID uuid.UUID, commandName string) (*ProcessedCommand, error) {
	if commandID == uuid.Nil {
		return nil, fmt.Errorf("%w: command id is required", ErrInvalidInput)
	}
	if sagaID == uuid.Nil {
		return nil, fmt.Errorf("%w: saga id is required", ErrInvalidInput)
	}
	if commandName == "" {
		return nil, fmt.Errorf("%w: command name is required", ErrInvalidInput)
	}
	return &ProcessedCommand{
		CommandID:   commandID,
		SagaID:      sagaID,
		CommandName: commandName,
		CreatedAt:   time.Now().UTC(),
	}, nil
}
