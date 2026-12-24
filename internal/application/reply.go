package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/alexeyco/relais/internal/domain"
)

var errResponseAddress = errors.New("reply requires --response")

// ReplyInput binds a response to the address given to the agent.
type ReplyInput struct {
	Address string
	Reply   domain.Reply
}

// SubmitReply validates and publishes an agent response.
type SubmitReply struct {
	writer ReplyWriter
}

// NewSubmitReply injects the response writer.
func NewSubmitReply(writer ReplyWriter) *SubmitReply {
	return &SubmitReply{writer: writer}
}

// Submit publishes a valid response to its destination.
func (s *SubmitReply) Submit(ctx context.Context, input ReplyInput) error {
	if input.Address == "" {
		return errResponseAddress
	}

	err := input.Reply.Validate()
	if err != nil {
		return fmt.Errorf("validate reply: %w", err)
	}

	err = s.writer.Publish(ctx, input.Address, input.Reply)
	if err != nil {
		return fmt.Errorf("publish reply: %w", err)
	}

	return nil
}
