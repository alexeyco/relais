package application_test

import (
	"errors"
	"testing"

	"github.com/alexeyco/relais/internal/application"
	"github.com/alexeyco/relais/internal/application/mocks"
	"github.com/alexeyco/relais/internal/domain"
	"go.uber.org/mock/gomock"
)

var errOperationFailed = errors.New("operation failed")

func reviewInput() application.ReviewInput {
	return application.ReviewInput{
		Origin:           domain.Origin{SessionID: "session", BlockID: "block", Agent: "codex", PID: 12},
		Project:          "/project",
		EditorExecutable: "/Applications/Zed.app/Contents/MacOS/zed",
	}
}

func TestReviewLifecycle(t *testing.T) {
	t.Parallel()

	failure := errOperationFailed
	tests := []struct {
		name         string
		workspaceErr error
		editorErr    error
		cleanupErr   error
	}{
		{name: "success"},
		{name: "workspace creation fails", workspaceErr: failure},
		{name: "editor fails", editorErr: failure},
		{name: "workspace cleanup fails", cleanupErr: failure},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			workspaces := mocks.NewMockWorkspaceFactory(ctrl)
			workspace := mocks.NewMockWorkspace(ctrl)
			editor := mocks.NewMockEditor(ctrl)
			input := reviewInput()
			ctx := t.Context()

			calls := []any{workspaces.EXPECT().Open(ctx, input.Origin).Return(workspace, tt.workspaceErr)}
			if tt.workspaceErr == nil {
				calls = append(calls,
					workspace.EXPECT().Directory().Return("/tmp/review"),
					editor.EXPECT().Run(ctx, application.EditorInput{
						Executable:      input.EditorExecutable,
						Project:         input.Project,
						Profile:         "/tmp/review",
						AgentExecutable: "/bin/relais",
						Origin:          input.Origin,
					}).Return(tt.editorErr),
				)

				calls = append(calls, workspace.EXPECT().Close().Return(tt.cleanupErr))
			}

			gomock.InOrder(calls...)

			review := application.NewReview(workspaces, editor, "/bin/relais")
			err := review.Run(ctx, input)

			want := errors.Join(tt.workspaceErr, tt.editorErr, tt.cleanupErr)
			if (err == nil) != (want == nil) || want != nil && !errors.Is(err, failure) {
				t.Fatalf("Run() = %v, want %v", err, want)
			}
		})
	}
}

func TestReviewRejectsInvalidInput(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	review := application.NewReview(
		mocks.NewMockWorkspaceFactory(ctrl),
		mocks.NewMockEditor(ctrl),
		"/bin/relais",
	)
	input := reviewInput()
	input.Project = ""

	err := review.Run(t.Context(), input)
	if err == nil {
		t.Fatal("missing project accepted")
	}

	err = review.Run(t.Context(), application.ReviewInput{})
	if err == nil {
		t.Fatal("missing origin accepted")
	}
}
