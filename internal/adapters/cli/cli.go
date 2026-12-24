// Package cli maps command-line flags and standard input to application commands.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/alexeyco/relais/internal/application"
	"github.com/alexeyco/relais/internal/domain"
)

var (
	errUnknownCommand   = errors.New("unknown command")
	errUsage            = errors.New("usage: relais review [flags] | relais acp [flags] | relais reply [flags]")
	errReviewFlags      = errors.New("review requires --session, --block, --agent, --pid and --project")
	errACPFlags         = errors.New("acp requires --session, --block, --agent, --pid and --workspace")
	errResponseAddress  = errors.New("reply requires --response")
	errResponseTooLarge = errors.New("response is too large")
)

const maxPayload = 32 << 20

// ACPInput identifies the original agent and the existing review workspace.
type ACPInput struct {
	Origin    domain.Origin
	Workspace string
}

// Command holds the parsed review, ACP, or reply input.
type Command struct {
	Review *application.ReviewInput
	ACP    *ACPInput
	Reply  *application.ReplyInput
}

// Parse reads CLI flags and the reply payload, when present.
func Parse(args []string, stdin io.Reader, stderr io.Writer, defaultEditor string) (Command, error) {
	if len(args) == 0 {
		return Command{}, errUsage
	}

	flags := flag.NewFlagSet(args[0], flag.ContinueOnError)
	flags.SetOutput(stderr)

	switch args[0] {
	case "review":
		return parseReview(flags, args[1:], defaultEditor)
	case "acp":
		return parseACP(flags, args[1:])
	case "reply":
		return parseReply(flags, args[1:], stdin)
	default:
		return Command{}, fmt.Errorf("%w %q", errUnknownCommand, args[0])
	}
}

func parseReview(flags *flag.FlagSet, args []string, defaultEditor string) (Command, error) {
	var input application.ReviewInput

	originFlags(flags, &input.Origin)
	flags.StringVar(&input.Project, "project", "", "Git repository to open")
	flags.StringVar(&input.EditorExecutable, "zed", defaultEditor, "Zed executable")

	err := flags.Parse(args)
	if err != nil {
		return Command{}, fmt.Errorf("parse review flags: %w", err)
	}

	err = input.Origin.Validate()
	if err != nil || input.Project == "" {
		return Command{}, errReviewFlags
	}

	return Command{Review: &input}, nil
}

func originFlags(flags *flag.FlagSet, origin *domain.Origin) {
	flags.StringVar(&origin.SessionID, "session", "", "Rex session ID")
	flags.StringVar(&origin.BlockID, "block", "", "Rex block ID")
	flags.StringVar(&origin.Agent, "agent", "", "Agent name")
	flags.IntVar(&origin.PID, "pid", 0, "Original foreground process ID")
}

func parseACP(flags *flag.FlagSet, args []string) (Command, error) {
	var input ACPInput

	originFlags(flags, &input.Origin)
	flags.StringVar(&input.Workspace, "workspace", "", "Review workspace")

	err := flags.Parse(args)
	if err != nil {
		return Command{}, fmt.Errorf("parse ACP flags: %w", err)
	}

	err = input.Origin.Validate()
	if err != nil || input.Workspace == "" {
		return Command{}, errACPFlags
	}

	return Command{ACP: &input}, nil
}

func parseReply(flags *flag.FlagSet, args []string, stdin io.Reader) (Command, error) {
	response := flags.String("response", "", "Response file from the request")
	kind := flags.String("kind", "", "rewrite or text")

	err := flags.Parse(args)
	if err != nil {
		return Command{}, fmt.Errorf("parse reply flags: %w", err)
	}

	if *response == "" {
		return Command{}, errResponseAddress
	}

	content, err := io.ReadAll(io.LimitReader(stdin, maxPayload+1))
	if err != nil {
		return Command{}, fmt.Errorf("read reply: %w", err)
	}

	if len(content) > maxPayload {
		return Command{}, errResponseTooLarge
	}

	return Command{Reply: &application.ReplyInput{
		Address: *response,
		Reply:   domain.Reply{Kind: domain.ReplyKind(*kind), Content: string(content)},
	}}, nil
}

// Execute dispatches the parsed command to its inbound port.
func (c Command) Execute(
	ctx context.Context,
	reviews application.ReviewRunner,
	replies application.ReplyPublisher,
) error {
	if c.Review != nil {
		err := reviews.Run(ctx, *c.Review)
		if err != nil {
			return fmt.Errorf("run review command: %w", err)
		}

		return nil
	}

	err := replies.Submit(ctx, *c.Reply)
	if err != nil {
		return fmt.Errorf("run reply command: %w", err)
	}

	return nil
}
