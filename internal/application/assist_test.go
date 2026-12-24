package application_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/alexeyco/relais/internal/application"
	"github.com/alexeyco/relais/internal/application/mocks"
	"github.com/alexeyco/relais/internal/domain"
	"go.uber.org/mock/gomock"
)

func TestAgentExchange(t *testing.T) {
	t.Parallel()

	failure := errOperationFailed
	valid := domain.Reply{Kind: domain.Text, Content: "Explanation"}
	tests := []struct {
		name       string
		createErr  error
		inspectErr error
		state      domain.AgentState
		deliverErr error
		awaitErr   error
		reply      domain.Reply
		removeErr  error
		want       string
	}{
		{name: "text", state: domain.AgentState{ForegroundPID: 12}, reply: valid},
		{name: "rewrite", state: domain.AgentState{ForegroundPID: 12}, reply: domain.Reply{Kind: domain.Rewrite, Content: "return 42"}},
		{name: "create failure", createErr: failure, want: "operation failed"},
		{name: "inspect failure", inspectErr: failure, want: "operation failed"},
		{name: "agent replaced", state: domain.AgentState{ForegroundPID: 13}, want: "no longer the foreground process"},
		{name: "delivery failure", state: domain.AgentState{ForegroundPID: 12}, deliverErr: failure, want: "operation failed"},
		{name: "await failure", state: domain.AgentState{ForegroundPID: 12}, awaitErr: failure, want: "operation failed"},
		{name: "invalid reply", state: domain.AgentState{ForegroundPID: 12}, reply: domain.Reply{Kind: domain.Text}, want: "text response is empty"},
		{name: "cleanup failure", state: domain.AgentState{ForegroundPID: 12}, reply: valid, removeErr: failure, want: "operation failed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			requests := mocks.NewMockRequestStore(ctrl)
			agent := mocks.NewMockAgentGateway(ctrl)
			origin := reviewInput().Origin
			payload := []byte("editor context")
			reference := "/tmp/review/request.json"

			calls := []any{requests.EXPECT().Create(gomock.Any(), payload).Return(reference, tt.createErr)}
			if tt.createErr == nil {
				calls = append(calls, agent.EXPECT().Inspect(gomock.Any(), origin).Return(tt.state, tt.inspectErr))
				if tt.inspectErr == nil && origin.Check(tt.state) == nil {
					calls = append(calls, agent.EXPECT().Deliver(gomock.Any(), origin, reference).Return(tt.deliverErr))
					if tt.deliverErr == nil {
						calls = append(calls, requests.EXPECT().Await(gomock.Any(), reference).Return(tt.reply, tt.awaitErr))
					}
				}

				calls = append(calls, requests.EXPECT().Remove(reference).Return(tt.removeErr))
			}

			gomock.InOrder(calls...)

			assist := application.NewAgentExchange(requests, agent, origin, time.Second)

			results, err := assist.Start(t.Context(), payload)
			if err != nil {
				t.Fatal(err)
			}

			result := <-results
			if tt.want != "" {
				if result.Err == nil || !strings.Contains(result.Err.Error(), tt.want) {
					t.Fatalf("exchange error = %v, want %q", result.Err, tt.want)
				}
			} else if result.Err != nil || result.Reply != tt.reply {
				t.Fatalf("exchange = %+v, want %+v", result, tt.reply)
			}
		})
	}
}

func TestAgentExchangeRejectsConcurrentRequestAndReleasesAfterCancellation(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	requests := mocks.NewMockRequestStore(ctrl)
	agent := mocks.NewMockAgentGateway(ctrl)
	origin := reviewInput().Origin
	payload := []byte("editor context")
	reference := "/tmp/request.json"
	waiting := make(chan struct{})
	state := domain.AgentState{ForegroundPID: origin.PID}
	expected := domain.Reply{Kind: domain.Rewrite, Content: "return 42"}

	gomock.InOrder(
		requests.EXPECT().Create(gomock.Any(), payload).Return(reference, nil),
		agent.EXPECT().Inspect(gomock.Any(), origin).Return(state, nil),
		agent.EXPECT().Deliver(gomock.Any(), origin, reference).Return(nil),
		requests.EXPECT().Await(gomock.Any(), reference).DoAndReturn(func(ctx context.Context, _ string) (domain.Reply, error) {
			close(waiting)
			<-ctx.Done()

			return domain.Reply{}, ctx.Err()
		}),
		requests.EXPECT().Remove(reference).Return(nil),
		requests.EXPECT().Create(gomock.Any(), payload).Return(reference, nil),
		agent.EXPECT().Inspect(gomock.Any(), origin).Return(state, nil),
		agent.EXPECT().Deliver(gomock.Any(), origin, reference).Return(nil),
		requests.EXPECT().Await(gomock.Any(), reference).Return(expected, nil),
		requests.EXPECT().Remove(reference).Return(nil),
	)

	assist := application.NewAgentExchange(requests, agent, origin, time.Second)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	results, err := assist.Start(ctx, payload)
	if err != nil {
		t.Fatal(err)
	}

	<-waiting

	_, err = assist.Start(t.Context(), payload)
	if !errors.Is(err, application.ErrBusy) {
		t.Fatalf("second Start() = %v, want ErrBusy", err)
	}

	cancel()

	if result := <-results; !errors.Is(result.Err, context.Canceled) {
		t.Fatalf("cancelled result = %v", result.Err)
	}

	_, err = assist.Start(ctx, payload)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Start() with cancelled context = %v", err)
	}

	results, err = assist.Start(t.Context(), payload)
	if err != nil {
		t.Fatal(err)
	}

	if result := <-results; result.Err != nil || result.Reply != expected {
		t.Fatalf("result after cancellation = %+v", result)
	}
}

func TestAgentExchangeWaitsForBusyAgent(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	requests := mocks.NewMockRequestStore(ctrl)
	agent := mocks.NewMockAgentGateway(ctrl)
	origin := reviewInput().Origin
	payload := []byte("editor context")
	reference := "/tmp/request.json"
	state := domain.AgentState{ForegroundPID: origin.PID}
	busy := domain.AgentState{ForegroundPID: origin.PID, Busy: true}
	expected := domain.Reply{Kind: domain.Text, Content: "answer"}

	gomock.InOrder(
		requests.EXPECT().Create(gomock.Any(), payload).Return(reference, nil),
		agent.EXPECT().Inspect(gomock.Any(), origin).Return(busy, nil),
		agent.EXPECT().Inspect(gomock.Any(), origin).Return(state, nil),
		agent.EXPECT().Deliver(gomock.Any(), origin, reference).Return(nil),
		requests.EXPECT().Await(gomock.Any(), reference).Return(expected, nil),
		requests.EXPECT().Remove(reference).Return(nil),
	)

	exchange := application.NewAgentExchange(requests, agent, origin, 2*time.Second)

	results, err := exchange.Start(t.Context(), payload)
	if err != nil {
		t.Fatal(err)
	}

	if result := <-results; result.Err != nil || result.Reply != expected {
		t.Fatalf("result after waiting = %+v", result)
	}
}

func TestAgentExchangeCancelsWhileAgentIsBusy(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	requests := mocks.NewMockRequestStore(ctrl)
	agent := mocks.NewMockAgentGateway(ctrl)
	origin := reviewInput().Origin
	payload := []byte("editor context")
	reference := "/tmp/request.json"

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	gomock.InOrder(
		requests.EXPECT().Create(gomock.Any(), payload).Return(reference, nil),
		agent.EXPECT().Inspect(gomock.Any(), origin).DoAndReturn(func(context.Context, domain.Origin) (domain.AgentState, error) {
			cancel()

			return domain.AgentState{ForegroundPID: origin.PID, Busy: true}, nil
		}),
		requests.EXPECT().Remove(reference).Return(nil),
	)

	exchange := application.NewAgentExchange(requests, agent, origin, 2*time.Second)

	results, err := exchange.Start(ctx, payload)
	if err != nil {
		t.Fatal(err)
	}

	if result := <-results; !errors.Is(result.Err, context.Canceled) {
		t.Fatalf("cancelled result = %v", result.Err)
	}
}
