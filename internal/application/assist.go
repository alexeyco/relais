// Package application orchestrates review, request exchange, and reply submission through ports.
package application

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/alexeyco/relais/internal/domain"
)

// ErrBusy indicates that a review already has an active agent request.
var ErrBusy = errors.New("the agent is handling another Relais request")

// AgentExchange owns the request lifetime and permits one active turn per review.
type AgentExchange struct {
	requests RequestStore
	agent    AgentGateway
	origin   domain.Origin
	timeout  time.Duration
	mux      sync.Mutex
	active   *activeRequest
	closed   bool
}

type activeRequest struct {
	cancel context.CancelFunc
	done   chan struct{}
}

// NewAgentExchange binds the request storage and agent gateway to one review.
func NewAgentExchange(
	requests RequestStore, agent AgentGateway, origin domain.Origin, timeout time.Duration,
) *AgentExchange {
	return &AgentExchange{
		requests: requests,
		agent:    agent,
		origin:   origin,
		timeout:  timeout,
	}
}

// Start reserves the review and returns a channel that yields one result.
func (a *AgentExchange) Start(ctx context.Context, payload []byte) (<-chan AssistResult, error) {
	a.mux.Lock()
	defer a.mux.Unlock()

	err := ctx.Err()
	if err != nil {
		return nil, fmt.Errorf("start agent request: %w", err)
	}

	if a.closed {
		return nil, fmt.Errorf("start agent request: %w", context.Canceled)
	}

	if a.active != nil {
		return nil, ErrBusy
	}

	ctx, cancel := context.WithTimeout(ctx, a.timeout)
	request := &activeRequest{cancel: cancel, done: make(chan struct{})}
	a.active = request

	result := make(chan AssistResult, 1)
	go func() {
		defer close(result)

		reply, err := a.exchange(ctx, payload)

		cancel()

		a.mux.Lock()
		a.active = nil

		close(request.done)
		a.mux.Unlock()

		result <- AssistResult{Reply: reply, Err: err}
	}()

	return result, nil
}

// Close cancels the active request and waits for its files to be removed.
func (a *AgentExchange) Close() {
	a.mux.Lock()
	a.closed = true
	request := a.active
	a.mux.Unlock()

	if request != nil {
		request.cancel()
		<-request.done
	}
}

func (a *AgentExchange) exchange(ctx context.Context, payload []byte) (reply domain.Reply, err error) {
	reference, err := a.requests.Create(ctx, payload)
	if err != nil {
		return domain.Reply{}, fmt.Errorf("create request: %w", err)
	}
	defer func() { err = errors.Join(err, a.requests.Remove(reference)) }()

	err = a.waitForAgent(ctx)
	if err != nil {
		return domain.Reply{}, err
	}

	err = a.agent.Deliver(ctx, a.origin, reference)
	if err != nil {
		return domain.Reply{}, fmt.Errorf("deliver request: %w", err)
	}

	reply, err = a.requests.Await(ctx, reference)
	if err != nil {
		return domain.Reply{}, fmt.Errorf("await agent reply: %w", err)
	}

	err = reply.Validate()
	if err != nil {
		return domain.Reply{}, fmt.Errorf("validate agent reply: %w", err)
	}

	return reply, nil
}

func (a *AgentExchange) waitForAgent(ctx context.Context) error {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		state, err := a.agent.Inspect(ctx, a.origin)
		if err != nil {
			return fmt.Errorf("inspect agent: %w", err)
		}

		err = a.origin.Check(state)
		if !errors.Is(err, domain.ErrOriginBusy) {
			if err != nil {
				return fmt.Errorf("check origin: %w", err)
			}

			return nil
		}

		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for original agent: %w", ctx.Err())
		case <-ticker.C:
		}
	}
}
