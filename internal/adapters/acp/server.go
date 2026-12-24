// Package acp connects Zed's Agent Panel to the original Rex agent through ACP.
package acp

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"

	"github.com/alexeyco/relais/internal/application"
	protocol "github.com/coder/acp-go-sdk"
)

// Serve handles ACP messages until Zed disconnects or the process is cancelled.
func Serve(ctx context.Context, assistant application.Assistant, stdin io.Reader, stdout io.Writer) {
	defer assistant.Close()

	agent := &server{assistant: assistant}
	ready := make(chan struct{})

	// The SDK starts reading before its constructor assigns the connection.
	connection := protocol.NewAgentSideConnection(agent, stdout, readyReader{input: stdin, ready: ready})
	connection.SetLogger(slog.New(slog.DiscardHandler))
	agent.connection = connection

	close(ready)

	select {
	case <-ctx.Done():
	case <-connection.Done():
	}
}

type readyReader struct {
	input io.Reader
	ready <-chan struct{}
}

func (r readyReader) Read(buffer []byte) (int, error) {
	<-r.ready

	//nolint:wrapcheck // Preserve the reader's EOF and other read errors.
	return r.input.Read(buffer)
}

type server struct {
	assistant  application.Assistant
	connection *protocol.AgentSideConnection
	sessions   sync.Map
}

func (s *server) Initialize(_ context.Context, _ protocol.InitializeRequest) (protocol.InitializeResponse, error) {
	return protocol.InitializeResponse{
		ProtocolVersion: protocol.ProtocolVersionNumber,
		AgentInfo:       &protocol.Implementation{Name: "Relais", Version: "0.1.0"},
		AgentCapabilities: protocol.AgentCapabilities{
			PromptCapabilities: protocol.PromptCapabilities{EmbeddedContext: true},
		},
	}, nil
}

func (s *server) NewSession(_ context.Context, _ protocol.NewSessionRequest) (protocol.NewSessionResponse, error) {
	id := protocol.SessionId(rand.Text())
	s.sessions.Store(id, struct{}{})

	return protocol.NewSessionResponse{SessionId: id}, nil
}

func (s *server) Prompt(ctx context.Context, request protocol.PromptRequest) (protocol.PromptResponse, error) {
	_, exists := s.sessions.Load(request.SessionId)
	if !exists {
		//nolint:wrapcheck // Preserve the ACP error code.
		return protocol.PromptResponse{}, protocol.NewInvalidParams("unknown session")
	}

	payload, err := json.Marshal(request)
	if err != nil {
		return protocol.PromptResponse{}, fmt.Errorf("encode prompt: %w", err)
	}

	result, err := s.assistant.Start(ctx, payload)
	if errors.Is(err, context.Canceled) {
		return protocol.PromptResponse{StopReason: protocol.StopReasonCancelled}, nil
	}

	if err != nil {
		return protocol.PromptResponse{}, fmt.Errorf("start prompt: %w", err)
	}

	answer := <-result
	if errors.Is(answer.Err, context.Canceled) {
		return protocol.PromptResponse{StopReason: protocol.StopReasonCancelled}, nil
	}

	if answer.Err != nil {
		return protocol.PromptResponse{}, fmt.Errorf("agent prompt: %w", answer.Err)
	}

	err = s.connection.SessionUpdate(ctx, protocol.SessionNotification{
		SessionId: request.SessionId,
		Update:    protocol.UpdateAgentMessageText(answer.Reply.Content),
	})
	if errors.Is(err, context.Canceled) {
		return protocol.PromptResponse{StopReason: protocol.StopReasonCancelled}, nil
	}

	if err != nil {
		return protocol.PromptResponse{}, fmt.Errorf("send session update: %w", err)
	}

	return protocol.PromptResponse{StopReason: protocol.StopReasonEndTurn}, nil
}

// The SDK cancels the prompt context before calling this notification handler.
func (s *server) Cancel(_ context.Context, _ protocol.CancelNotification) error {
	return nil
}

func (s *server) Authenticate(
	_ context.Context, _ protocol.AuthenticateRequest,
) (protocol.AuthenticateResponse, error) {
	return protocol.AuthenticateResponse{}, unsupported("authenticate")
}

func (s *server) Logout(_ context.Context, _ protocol.LogoutRequest) (protocol.LogoutResponse, error) {
	return protocol.LogoutResponse{}, unsupported("logout")
}

func (s *server) CloseSession(
	_ context.Context, _ protocol.CloseSessionRequest,
) (protocol.CloseSessionResponse, error) {
	return protocol.CloseSessionResponse{}, unsupported("session/close")
}

func (s *server) DeleteSession(
	_ context.Context, _ protocol.DeleteSessionRequest,
) (protocol.DeleteSessionResponse, error) {
	return protocol.DeleteSessionResponse{}, unsupported("session/delete")
}

func (s *server) ListSessions(
	_ context.Context, _ protocol.ListSessionsRequest,
) (protocol.ListSessionsResponse, error) {
	return protocol.ListSessionsResponse{}, unsupported("session/list")
}

func (s *server) ResumeSession(
	_ context.Context, _ protocol.ResumeSessionRequest,
) (protocol.ResumeSessionResponse, error) {
	return protocol.ResumeSessionResponse{}, unsupported("session/resume")
}

func (s *server) SetSessionConfigOption(
	_ context.Context, _ protocol.SetSessionConfigOptionRequest,
) (protocol.SetSessionConfigOptionResponse, error) {
	return protocol.SetSessionConfigOptionResponse{}, unsupported("session/set_config_option")
}

func (s *server) SetSessionMode(
	_ context.Context, _ protocol.SetSessionModeRequest,
) (protocol.SetSessionModeResponse, error) {
	return protocol.SetSessionModeResponse{}, unsupported("session/set_mode")
}

func unsupported(method string) error {
	//nolint:wrapcheck // Preserve the ACP error code.
	return protocol.NewMethodNotFound(method)
}
