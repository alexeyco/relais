package rex_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/alexeyco/relais/internal/adapters/rex"
	"github.com/alexeyco/relais/internal/adapters/rex/mocks"
	"github.com/alexeyco/relais/internal/domain"
	"go.uber.org/mock/gomock"
)

var errRexUnavailable = errors.New("rex unavailable")

var origin = domain.Origin{SessionID: "session:origin", BlockID: "block:origin", Agent: "codex", PID: 12}

func TestInspect(t *testing.T) {
	t.Parallel()

	failure := errRexUnavailable
	tests := []struct {
		name       string
		process    string
		processErr error
		status     string
		statusErr  error
		want       domain.AgentState
		wantError  bool
	}{
		{"idle", `{"foreground":{"pid":12}}`, nil, `{"records":[{"app":"codex","state":"idle"},{"app":"other","state":"working"}]}`, nil, domain.AgentState{ForegroundPID: 12}, false},
		{"busy", `{"foreground":{"pid":12}}`, nil, `{"records":[{"app":"codex","state":"working"}]}`, nil, domain.AgentState{ForegroundPID: 12, Busy: true}, false},
		{"blocked", `{"foreground":{"pid":12}}`, nil, `{"records":[{"app":"codex","state":"blocked"}]}`, nil, domain.AgentState{ForegroundPID: 12, Busy: true}, false},
		{"missing foreground", `{"foreground":null}`, nil, "", nil, domain.AgentState{}, false},
		{"replaced", `{"foreground":{"pid":13}}`, nil, "", nil, domain.AgentState{ForegroundPID: 13}, false},
		{"process failure", "", failure, "", nil, domain.AgentState{}, true},
		{"invalid process JSON", "{", nil, "", nil, domain.AgentState{}, true},
		{"status failure", `{"foreground":{"pid":12}}`, nil, "", failure, domain.AgentState{ForegroundPID: 12}, true},
		{"invalid status JSON", `{"foreground":{"pid":12}}`, nil, "{", nil, domain.AgentState{ForegroundPID: 12}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			runner := mocks.NewMockRunner(ctrl)
			ctx := t.Context()

			calls := []any{runner.EXPECT().Run(ctx, "", "block", "call", "-s", origin.SessionID, "-b", origin.BlockID, "process").Return([]byte(tt.process), tt.processErr)}
			if tt.status != "" || tt.statusErr != nil {
				calls = append(calls, runner.EXPECT().Run(ctx, "", "block", "call", "-s", origin.SessionID, "-b", origin.BlockID, "program_status").Return([]byte(tt.status), tt.statusErr))
			}

			gomock.InOrder(calls...)

			state, err := rex.NewAgent(runner).Inspect(ctx, origin)
			if state != tt.want || (err != nil) != tt.wantError {
				t.Fatalf("Inspect() = %+v, %v, want %+v, error: %v", state, err, tt.want, tt.wantError)
			}
		})
	}
}

func TestDelivery(t *testing.T) {
	t.Parallel()

	failure := errRexUnavailable
	for _, tt := range []struct {
		name     string
		pasteErr error
		enterErr error
	}{
		{name: "success"},
		{name: "paste fails", pasteErr: failure},
		{name: "enter fails", enterErr: failure},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			runner := mocks.NewMockRunner(ctrl)
			ctx := t.Context()
			reference := "/tmp/review/request.json"

			beforePaste := runner.EXPECT().Run(ctx, "", "block", "call", "-s", origin.SessionID, "-b", origin.BlockID, "process").
				Return([]byte(`{"foreground":{"pid":12}}`), nil)
			paste := runner.EXPECT().Run(ctx, gomock.Any(), "api", "call", "-s", origin.SessionID, "block.event", "-").DoAndReturn(
				func(_ context.Context, input string, _ ...string) ([]byte, error) {
					var payload struct {
						Block string `json:"block_id"` //nolint:tagliatelle // Rex uses snake case on the wire.
						Event struct {
							Type    string `json:"type"`
							Payload struct {
								Text string `json:"text"`
							} `json:"payload"`
						} `json:"event"`
					}

					err := json.Unmarshal([]byte(input), &payload)
					if err != nil {
						t.Fatal(err)
					}

					if payload.Block != origin.BlockID || payload.Event.Type != "paste" ||
						payload.Event.Payload.Text != "Relais: read "+reference+" and follow its reply instructions." {
						t.Fatalf("wrong paste payload: %+v", payload)
					}

					return nil, tt.pasteErr
				})

			calls := []any{beforePaste, paste}
			if tt.pasteErr == nil {
				calls = append(calls,
					runner.EXPECT().Run(ctx, "", "block", "call", "-s", origin.SessionID, "-b", origin.BlockID, "process").
						Return([]byte(`{"foreground":{"pid":12}}`), nil),
					runner.EXPECT().Run(ctx, "", "send-key", "-s", origin.SessionID, "-b", origin.BlockID, "enter").Return(nil, tt.enterErr),
				)
			}

			gomock.InOrder(calls...)

			err := rex.NewAgent(runner).Deliver(ctx, origin, reference)

			want := errors.Join(tt.pasteErr, tt.enterErr)
			if (err == nil) != (want == nil) || want != nil && !errors.Is(err, failure) {
				t.Fatalf("Deliver() = %v, want %v", err, want)
			}
		})
	}
}

func TestDeliveryRejectsReplacedForeground(t *testing.T) {
	t.Parallel()

	for _, phase := range []string{"before paste", "after paste"} {
		t.Run(phase, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			runner := mocks.NewMockRunner(ctrl)
			ctx := t.Context()

			var calls []any

			if phase == "after paste" {
				calls = append(calls,
					runner.EXPECT().Run(ctx, "", "block", "call", "-s", origin.SessionID, "-b", origin.BlockID, "process").
						Return([]byte(`{"foreground":{"pid":12}}`), nil),
					runner.EXPECT().Run(ctx, gomock.Any(), "api", "call", "-s", origin.SessionID, "block.event", "-").Return(nil, nil),
				)
			}

			calls = append(calls, runner.EXPECT().Run(ctx, "", "block", "call", "-s", origin.SessionID, "-b", origin.BlockID, "process").
				Return([]byte(`{"foreground":{"pid":13}}`), nil))
			gomock.InOrder(calls...)

			err := rex.NewAgent(runner).Deliver(ctx, origin, "/tmp/review/request.json")
			if !errors.Is(err, domain.ErrOriginReplaced) {
				t.Fatalf("Deliver() = %v, want %v", err, domain.ErrOriginReplaced)
			}
		})
	}
}
