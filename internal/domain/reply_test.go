package domain_test

import (
	"testing"

	"github.com/alexeyco/relais/internal/domain"
)

func TestReplyValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		reply domain.Reply
		valid bool
	}{
		{"rewrite", domain.Reply{Kind: domain.Rewrite, Content: "return 42"}, true},
		{"delete", domain.Reply{Kind: domain.Rewrite}, true},
		{"text", domain.Reply{Kind: domain.Text, Content: "Explanation"}, true},
		{"whitespace text", domain.Reply{Kind: domain.Text, Content: " \n\t "}, false},
		{"unknown kind", domain.Reply{Kind: "unknown", Content: "text"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.reply.Validate()
			if (err == nil) != tt.valid {
				t.Fatalf("Validate() = %v, want valid = %v", err, tt.valid)
			}
		})
	}
}
