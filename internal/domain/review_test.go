package domain_test

import (
	"strings"
	"testing"

	"github.com/alexeyco/relais/internal/domain"
)

func TestOriginValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		origin domain.Origin
		valid  bool
	}{
		{"complete", domain.Origin{SessionID: "session", BlockID: "block", Agent: "codex", PID: 12}, true},
		{"missing session", domain.Origin{BlockID: "block", Agent: "codex", PID: 12}, false},
		{"missing block", domain.Origin{SessionID: "session", Agent: "codex", PID: 12}, false},
		{"missing agent", domain.Origin{SessionID: "session", BlockID: "block", PID: 12}, false},
		{"invalid PID", domain.Origin{SessionID: "session", BlockID: "block", Agent: "codex", PID: 0}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.origin.Validate()
			if (err == nil) != tt.valid {
				t.Fatalf("Validate() = %v, want valid = %v", err, tt.valid)
			}
		})
	}
}

func TestOriginCheck(t *testing.T) {
	t.Parallel()

	origin := domain.Origin{PID: 12}
	tests := []struct {
		name  string
		state domain.AgentState
		want  string
	}{
		{"idle", domain.AgentState{ForegroundPID: 12}, ""},
		{"replaced", domain.AgentState{ForegroundPID: 34}, "no longer the foreground process"},
		{"missing", domain.AgentState{}, "no longer the foreground process"},
		{"busy", domain.AgentState{ForegroundPID: 12, Busy: true}, "original agent is busy"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := origin.Check(tt.state)
			if tt.want == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Check() = %v, want %q", err, tt.want)
			}
		})
	}
}
