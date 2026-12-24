package cli_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/alexeyco/relais/internal/adapters/cli"
	"github.com/alexeyco/relais/internal/application"
	"github.com/alexeyco/relais/internal/application/mocks"
	"github.com/alexeyco/relais/internal/domain"
	"go.uber.org/mock/gomock"
)

var errReviewFailed = errors.New("review failed")

func TestReviewCommand(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	review := mocks.NewMockReviewRunner(ctrl)
	ctx := t.Context()

	command, err := cli.Parse([]string{
		"review", "--session", "session", "--block", "block", "--agent", "codex",
		"--pid", "12", "--project", "/path with spaces", "--zed", "/custom/zed",
	}, strings.NewReader(""), io.Discard, "/default/zed")
	if err != nil {
		t.Fatal(err)
	}

	failure := errReviewFailed
	review.EXPECT().Run(ctx, application.ReviewInput{
		Origin:           domain.Origin{SessionID: "session", BlockID: "block", Agent: "codex", PID: 12},
		Project:          "/path with spaces",
		EditorExecutable: "/custom/zed",
	}).Return(failure)

	err = command.Execute(ctx, review, nil)
	if !errors.Is(err, failure) {
		t.Fatalf("Execute() = %v, want %v", err, failure)
	}
}

func TestReplyCommand(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	replies := mocks.NewMockReplyPublisher(ctrl)
	ctx := t.Context()

	command, err := cli.Parse([]string{"reply", "--response", "/tmp/response.json", "--kind", "text"}, strings.NewReader("answer\n"), io.Discard, "/default/zed")
	if err != nil {
		t.Fatal(err)
	}

	replies.EXPECT().Submit(ctx, application.ReplyInput{
		Address: "/tmp/response.json",
		Reply:   domain.Reply{Kind: domain.Text, Content: "answer\n"},
	}).Return(nil)

	err = command.Execute(ctx, nil, replies)
	if err != nil {
		t.Fatal(err)
	}
}

func TestInvalidCommands(t *testing.T) {
	t.Parallel()

	for _, args := range [][]string{
		nil,
		{"unknown"},
		{"review"},
		{"review", "--pid", "text"},
		{"reply"},
		{"reply", "--unknown"},
	} {
		_, err := cli.Parse(args, strings.NewReader(""), io.Discard, "/default/zed")
		if err == nil {
			t.Fatalf("accepted invalid command %v", args)
		}
	}
}

func TestACPCommand(t *testing.T) {
	t.Parallel()

	command, err := cli.Parse([]string{
		"acp", "--session", "session", "--block", "block", "--agent", "codex",
		"--pid", "12", "--workspace", "/tmp/review",
	}, strings.NewReader(""), io.Discard, "/default/zed")
	if err != nil {
		t.Fatal(err)
	}

	want := cli.ACPInput{
		Origin:    domain.Origin{SessionID: "session", BlockID: "block", Agent: "codex", PID: 12},
		Workspace: "/tmp/review",
	}
	if command.ACP == nil || *command.ACP != want {
		t.Fatalf("ACP command = %+v", command)
	}
}
