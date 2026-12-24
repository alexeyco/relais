// Package files owns the temporary profiles and atomic request and response files.
package files

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/alexeyco/relais/internal/domain"
)

// replyFile preserves the on-disk contract used by independently running
// review and reply commands.
type replyFile struct {
	Kind    domain.ReplyKind `json:"kind"`
	Content string           `json:"content"`
}

// ReplyWriter publishes a response file for the waiting review.
type ReplyWriter struct{}

// Publish writes a complete response exactly once.
func (ReplyWriter) Publish(ctx context.Context, address string, reply domain.Reply) error {
	err := ctx.Err()
	if err != nil {
		return fmt.Errorf("publish cancelled: %w", err)
	}

	data, err := json.Marshal(replyFile{Kind: reply.Kind, Content: reply.Content})
	if err != nil {
		return fmt.Errorf("encode reply: %w", err)
	}

	file, err := os.CreateTemp(filepath.Dir(address), ".response-")
	if err != nil {
		return fmt.Errorf("create temporary reply: %w", err)
	}

	defer func() { _ = os.Remove(file.Name()) }()

	_, err = file.Write(data)
	if err != nil {
		_ = file.Close()

		return fmt.Errorf("write reply: %w", err)
	}

	err = file.Close()
	if err != nil {
		return fmt.Errorf("close reply: %w", err)
	}

	err = ctx.Err()
	if err != nil {
		return fmt.Errorf("publish cancelled: %w", err)
	}

	// Publish only complete JSON, and reject a second reply to the same request.
	err = os.Link(file.Name(), address)
	if err != nil {
		return fmt.Errorf("publish response file: %w", err)
	}

	return nil
}
