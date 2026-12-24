// Package domain defines the review origin and valid agent responses.
package domain

import (
	"errors"
	"strings"
)

var (
	// ErrEmptyText means a textual reply contains no content.
	ErrEmptyText = errors.New("text response is empty")
	// ErrReplyKind means the reply kind is unsupported.
	ErrReplyKind = errors.New("response kind must be rewrite or text")
)

// ReplyKind determines whether the answer previews a change or displays text.
type ReplyKind string

// Rewrite and Text are the two supported reply kinds.
const (
	Rewrite ReplyKind = "rewrite"
	Text    ReplyKind = "text"
)

// Reply contains the replacement or textual answer from the original agent.
type Reply struct {
	Kind    ReplyKind
	Content string
}

// Validate permits empty replacements while requiring a nonempty textual answer.
func (r Reply) Validate() error {
	switch r.Kind {
	case Rewrite:
		return nil
	case Text:
		if strings.TrimSpace(r.Content) != "" {
			return nil
		}

		return ErrEmptyText
	default:
		return ErrReplyKind
	}
}
