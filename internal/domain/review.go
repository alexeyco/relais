package domain

import "errors"

var (
	// ErrInvalidOrigin means the captured origin is incomplete.
	ErrInvalidOrigin = errors.New("review requires --session, --block, --agent and --pid")
	// ErrOriginReplaced means the original process has left the terminal.
	ErrOriginReplaced = errors.New("the original agent is no longer the foreground process")
	// ErrOriginBusy means the agent cannot accept input yet.
	ErrOriginBusy = errors.New("the original agent is busy; wait for its current task to finish")
)

// Origin identifies the agent and the foreground process that started a review.
type Origin struct {
	SessionID string
	BlockID   string
	Agent     string
	PID       int
}

// Validate checks that the original session, block, agent, and PID were captured.
func (o Origin) Validate() error {
	if o.SessionID == "" || o.BlockID == "" || o.Agent == "" || o.PID <= 0 {
		return ErrInvalidOrigin
	}

	return nil
}

// AgentState describes the current availability of the origin terminal.
type AgentState struct {
	ForegroundPID int
	Busy          bool
}

// Check ensures that the captured process still owns the terminal and can accept input.
func (o Origin) Check(state AgentState) error {
	if state.ForegroundPID != o.PID {
		return ErrOriginReplaced
	}

	if state.Busy {
		return ErrOriginBusy
	}

	return nil
}
