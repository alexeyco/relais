package application

import (
	"context"
	"errors"
	"fmt"

	"github.com/alexeyco/relais/internal/domain"
)

var errProjectRequired = errors.New("review requires --project")

// ErrReviewOpen indicates that the origin pane already has a running review.
var ErrReviewOpen = errors.New("a Relais review is already open for this terminal")

// ReviewInput identifies the origin and the project to open.
type ReviewInput struct {
	Origin           domain.Origin
	Project          string
	EditorExecutable string
}

// Review owns the lifecycle of the workspace and editor.
type Review struct {
	workspaces WorkspaceFactory
	editor     Editor
	executable string
}

// NewReview injects the ports needed to run a review.
func NewReview(workspaces WorkspaceFactory, editor Editor, executable string) *Review {
	return &Review{workspaces: workspaces, editor: editor, executable: executable}
}

// Run starts an isolated review and releases its resources in reverse order.
func (r *Review) Run(ctx context.Context, input ReviewInput) (err error) {
	err = input.Origin.Validate()
	if err != nil {
		return fmt.Errorf("validate origin: %w", err)
	}

	if input.Project == "" {
		return errProjectRequired
	}

	workspace, err := r.workspaces.Open(ctx, input.Origin)
	if err != nil {
		return fmt.Errorf("open workspace: %w", err)
	}

	defer func() { err = errors.Join(err, workspace.Close()) }()

	err = r.editor.Run(ctx, EditorInput{
		Executable:      input.EditorExecutable,
		Project:         input.Project,
		Profile:         workspace.Directory(),
		AgentExecutable: r.executable,
		Origin:          input.Origin,
	})
	if err != nil {
		return fmt.Errorf("run editor: %w", err)
	}

	return nil
}
