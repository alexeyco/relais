package application

import (
	"context"

	"github.com/alexeyco/relais/internal/domain"
)

//go:generate go tool mockgen -source=ports.go -destination=mocks/ports.go -package=mocks

// Assistant is the inbound port for submitting an agent prompt. The payload
// contains the editor's complete context and remains opaque to the application.
type Assistant interface {
	Start(ctx context.Context, payload []byte) (<-chan AssistResult, error)
	Close()
}

// AssistResult is the completed turn or the error that prevented its completion.
type AssistResult struct {
	Reply domain.Reply
	Err   error
}

// RequestStore owns the request lifetime and its response.
type RequestStore interface {
	Create(ctx context.Context, payload []byte) (reference string, err error)
	Await(ctx context.Context, reference string) (domain.Reply, error)
	Remove(reference string) error
}

// AgentGateway inspects and submits requests to the original agent terminal.
type AgentGateway interface {
	Inspect(ctx context.Context, origin domain.Origin) (domain.AgentState, error)
	Deliver(ctx context.Context, origin domain.Origin, reference string) error
}

// Workspace owns the temporary editor profile and every request in a review.
type Workspace interface {
	RequestStore
	Directory() string
	Close() error
}

// WorkspaceFactory allocates review-owned editor and request storage.
type WorkspaceFactory interface {
	Open(ctx context.Context, origin domain.Origin) (Workspace, error)
}

// EditorInput configures the editor process for one review.
type EditorInput struct {
	Executable      string
	Project         string
	Profile         string
	AgentExecutable string
	Origin          domain.Origin
}

// Editor runs the editor until the review ends.
type Editor interface {
	Run(ctx context.Context, input EditorInput) error
}

// ReplyWriter publishes the validated response at its destination.
type ReplyWriter interface {
	Publish(ctx context.Context, address string, reply domain.Reply) error
}

// ReviewRunner and ReplyPublisher are the inbound ports for the CLI commands.
type ReviewRunner interface {
	Run(ctx context.Context, input ReviewInput) error
}

// ReplyPublisher is the inbound port for the reply command.
type ReplyPublisher interface {
	Submit(ctx context.Context, input ReplyInput) error
}
