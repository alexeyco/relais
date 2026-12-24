// Package rex communicates with the original agent terminal through Rex CLI commands.
package rex

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/alexeyco/relais/internal/domain"
)

//go:generate go tool mockgen -source=agent.go -destination=mocks/agent.go -package=mocks

// Runner executes a Rex command with an explicit argument list and input.
type Runner interface {
	Run(ctx context.Context, input string, args ...string) ([]byte, error)
}

// Agent implements the original terminal inspection and delivery port.
type Agent struct {
	runner Runner
}

// NewAgent uses the supplied Rex command runner.
func NewAgent(runner Runner) *Agent {
	return &Agent{runner: runner}
}

// Inspect reports the foreground PID and busy state of the origin terminal.
func (a *Agent) Inspect(ctx context.Context, origin domain.Origin) (domain.AgentState, error) {
	pid, err := a.foregroundPID(ctx, origin)
	if err != nil {
		return domain.AgentState{}, err
	}

	state := domain.AgentState{ForegroundPID: pid}
	if pid != origin.PID {
		return state, nil
	}

	state.Busy, err = a.busy(ctx, origin)

	return state, err
}

// Deliver pastes the request reference and submits it to the selected terminal.
func (a *Agent) Deliver(ctx context.Context, origin domain.Origin, reference string) error {
	message := fmt.Sprintf("Relais: read %s and follow its reply instructions.", reference)

	payload, err := json.Marshal(map[string]any{
		"block_id": origin.BlockID,
		"event": map[string]any{
			"type":    "paste",
			"payload": map[string]string{"text": message},
		},
	})
	if err != nil {
		return fmt.Errorf("encode paste event: %w", err)
	}

	err = a.checkForeground(ctx, origin)
	if err != nil {
		return err
	}

	_, err = a.runner.Run(ctx, string(payload), "api", "call", "-s", origin.SessionID, "block.event", "-")
	if err != nil {
		return fmt.Errorf("paste request reference: %w", err)
	}

	err = a.checkForeground(ctx, origin)
	if err != nil {
		return err
	}

	_, err = a.runner.Run(ctx, "", "send-key", "-s", origin.SessionID, "-b", origin.BlockID, "enter")
	if err != nil {
		return fmt.Errorf("submit request: %w", err)
	}

	return nil
}

func (a *Agent) checkForeground(ctx context.Context, origin domain.Origin) error {
	pid, err := a.foregroundPID(ctx, origin)
	if err != nil {
		return err
	}

	err = origin.Check(domain.AgentState{ForegroundPID: pid})
	if err != nil {
		return fmt.Errorf("check foreground before input: %w", err)
	}

	return nil
}

func (a *Agent) foregroundPID(ctx context.Context, origin domain.Origin) (int, error) {
	output, err := a.runner.Run(ctx, "", "block", "call", "-s", origin.SessionID, "-b", origin.BlockID, "process")
	if err != nil {
		return 0, fmt.Errorf("read foreground process: %w", err)
	}

	var process struct {
		Foreground *struct {
			PID int `json:"pid"`
		} `json:"foreground"`
	}

	err = json.Unmarshal(output, &process)
	if err != nil {
		return 0, fmt.Errorf("decode foreground process: %w", err)
	}

	if process.Foreground != nil {
		return process.Foreground.PID, nil
	}

	return 0, nil
}

func (a *Agent) busy(ctx context.Context, origin domain.Origin) (bool, error) {
	output, err := a.runner.Run(ctx, "", "block", "call", "-s", origin.SessionID, "-b", origin.BlockID, "program_status")
	if err != nil {
		return false, fmt.Errorf("read agent status: %w", err)
	}

	var status struct {
		Records []struct {
			App   string `json:"app"`
			State string `json:"state"`
		} `json:"records"`
	}

	err = json.Unmarshal(output, &status)
	if err != nil {
		return false, fmt.Errorf("decode agent status: %w", err)
	}

	for _, record := range status.Records {
		if record.App == origin.Agent && (record.State == "working" || record.State == "blocked") {
			return true, nil
		}
	}

	return false, nil
}
