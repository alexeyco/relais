package acp_test

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"testing"
	"time"

	"github.com/alexeyco/relais/internal/adapters/acp"
	"github.com/alexeyco/relais/internal/adapters/files"
	"github.com/alexeyco/relais/internal/application"
	"github.com/alexeyco/relais/internal/application/mocks"
	"github.com/alexeyco/relais/internal/domain"
	"go.uber.org/mock/gomock"
)

func TestPromptRoundTrip(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	assistant := mocks.NewMockAssistant(ctrl)
	assistant.EXPECT().Close()

	input, client := io.Pipe()
	responses, output := io.Pipe()
	scanner := bufio.NewScanner(responses)
	done := make(chan struct{})

	go func() {
		defer close(done)

		acp.Serve(t.Context(), assistant, input, output)
	}()

	t.Cleanup(func() {
		_ = client.Close()
		_ = responses.Close()

		<-done
	})

	send(t, client, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":1,"clientCapabilities":{}}}`)

	initialized := receive(t, scanner)
	if initialized["id"] != float64(1) || initialized["error"] != nil {
		t.Fatalf("initialize: %v", initialized)
	}

	send(t, client, `{"jsonrpc":"2.0","id":2,"method":"session/new","params":{"cwd":"/tmp/project","mcpServers":[]}}`)
	created := receive(t, scanner)

	result, ok := created["result"].(map[string]any)
	if !ok {
		t.Fatalf("new session: %v", created)
	}

	session, ok := result["sessionId"].(string)
	if !ok || session == "" {
		t.Fatalf("invalid session: %v", result)
	}

	answer := make(chan application.AssistResult, 1)
	answer <- application.AssistResult{Reply: domain.Reply{Kind: domain.Text, Content: "Agent answer"}}

	close(answer)

	assistant.EXPECT().Start(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, payload []byte) (<-chan application.AssistResult, error) {
		var prompt struct {
			SessionID string `json:"sessionId"`
			Prompt    []struct {
				Text     string `json:"text"`
				Resource struct {
					Text string `json:"text"`
				} `json:"resource"`
			} `json:"prompt"`
		}

		err := json.Unmarshal(payload, &prompt)
		if err != nil || prompt.SessionID != session || len(prompt.Prompt) != 4 {
			t.Errorf("unexpected prompt: %s, %v", payload, err)
		} else if prompt.Prompt[0].Resource.Text != "first selection" || prompt.Prompt[1].Text != "First comment" ||
			prompt.Prompt[2].Resource.Text != "second selection" || prompt.Prompt[3].Text != "Second comment" {
			t.Errorf("selections and comments did not arrive together in order: %s", payload)
		}

		return answer, nil
	})

	send(t, client, `{"jsonrpc":"2.0","id":3,"method":"session/prompt","params":{"sessionId":"`+session+`","prompt":[`+
		`{"type":"resource","resource":{"uri":"file:///tmp/project/main.go#L1:2","text":"first selection"}},`+
		`{"type":"text","text":"First comment"},`+
		`{"type":"resource","resource":{"uri":"file:///tmp/project/main.go#L8:9","text":"second selection"}},`+
		`{"type":"text","text":"Second comment"}]}}`)

	update := receive(t, scanner)
	if update["method"] != "session/update" {
		t.Fatalf("expected session update: %v", update)
	}

	params, ok := update["params"].(map[string]any)
	if !ok || params["sessionId"] != session {
		t.Fatalf("wrong session update: %v", update)
	}

	chunk, ok := params["update"].(map[string]any)
	if !ok || chunk["sessionUpdate"] != "agent_message_chunk" {
		t.Fatalf("wrong update type: %v", params)
	}

	content, ok := chunk["content"].(map[string]any)
	if !ok || content["text"] != "Agent answer" {
		t.Fatalf("wrong answer: %v", chunk)
	}

	completed := receive(t, scanner)

	result, ok = completed["result"].(map[string]any)
	if !ok || result["stopReason"] != "end_turn" {
		t.Fatalf("prompt did not complete: %v", completed)
	}
}

func TestDisconnectRemovesPendingRequest(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	ctrl := gomock.NewController(t)
	agent := mocks.NewMockAgentGateway(ctrl)
	origin := domain.Origin{SessionID: "session", BlockID: "block", Agent: "codex", PID: 12}
	request := make(chan string, 1)

	gomock.InOrder(
		agent.EXPECT().Inspect(gomock.Any(), origin).Return(domain.AgentState{ForegroundPID: origin.PID}, nil),
		agent.EXPECT().Deliver(gomock.Any(), origin, gomock.Any()).DoAndReturn(func(_ context.Context, _ domain.Origin, path string) error {
			request <- path

			return nil
		}),
	)

	assistant := application.NewAgentExchange(files.Attach(t.TempDir(), "relais"), agent, origin, time.Minute)
	input, client := io.Pipe()
	responses, output := io.Pipe()

	done := make(chan struct{})
	go func() {
		defer close(done)

		acp.Serve(ctx, assistant, input, output)
	}()

	t.Cleanup(func() {
		_ = client.Close()
		_ = responses.Close()
	})

	send(t, client, `{"jsonrpc":"2.0","id":1,"method":"session/new","params":{"cwd":"/tmp/project","mcpServers":[]}}`)
	created := receive(t, bufio.NewScanner(responses))

	result, ok := created["result"].(map[string]any)
	if !ok {
		t.Fatalf("new session: %v", created)
	}

	session, ok := result["sessionId"].(string)
	if !ok {
		t.Fatalf("invalid session: %v", result)
	}

	send(t, client, `{"jsonrpc":"2.0","id":2,"method":"session/prompt","params":{"sessionId":"`+session+`","prompt":[{"type":"text","text":"Review"}]}}`)

	var reference string
	select {
	case reference = <-request:
	case <-ctx.Done():
		t.Fatal("agent did not receive request")
	}

	err := client.Close()
	if err != nil {
		t.Fatal(err)
	}

	select {
	case <-done:
	case <-ctx.Done():
		t.Fatal("server did not stop")
	}

	_, err = os.Stat(reference)
	if !os.IsNotExist(err) {
		t.Fatalf("request exists after disconnect: %v", err)
	}
}

func send(t *testing.T, writer io.Writer, message string) {
	t.Helper()

	_, err := io.WriteString(writer, message+"\n")
	if err != nil {
		t.Fatal(err)
	}
}

func receive(t *testing.T, scanner *bufio.Scanner) map[string]any {
	t.Helper()

	if !scanner.Scan() {
		t.Fatalf("ACP connection ended: %v", scanner.Err())
	}

	var message map[string]any

	err := json.Unmarshal(scanner.Bytes(), &message)
	if err != nil {
		t.Fatal(err)
	}

	return message
}
