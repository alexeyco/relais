package files_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alexeyco/relais/internal/adapters/files"
	"github.com/alexeyco/relais/internal/application"
	"github.com/alexeyco/relais/internal/domain"
)

func TestWorkspaceRoundTrip(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	workspace := openWorkspace(ctx, t, "/path with spaces/relais")

	payload := []byte(`{"messages":[{"role":"user","content":"<selected code>"}]}`)

	reference, err := workspace.Create(ctx, payload)
	if err != nil {
		t.Fatal(err)
	}

	//nolint:gosec // The reference was created in the temporary test workspace.
	data, err := os.ReadFile(reference)
	if err != nil {
		t.Fatal(err)
	}

	var request struct {
		Instructions string          `json:"instructions"`
		Request      json.RawMessage `json:"request"`
	}

	err = json.Unmarshal(data, &request)
	if err != nil {
		t.Fatal(err)
	}

	var decoded, expected map[string]any

	err = json.Unmarshal(request.Request, &decoded)
	if err != nil {
		t.Fatal(err)
	}

	err = json.Unmarshal(payload, &expected)
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(decoded, expected) {
		t.Fatal("request payload was changed")
	}

	response := filepath.Join(filepath.Dir(reference), "response.json")
	if !strings.Contains(request.Instructions, "'/path with spaces/relais' reply --response '"+response+"'") {
		t.Fatal("request is missing its reply command")
	}

	writer := files.ReplyWriter{}

	reply := domain.Reply{Kind: domain.Rewrite, Content: "return 42\n"}

	err = writer.Publish(ctx, response, reply)
	if err != nil {
		t.Fatal(err)
	}

	err = writer.Publish(ctx, response, domain.Reply{Kind: domain.Text, Content: "duplicate"})
	if err == nil {
		t.Fatal("duplicate response succeeded")
	}

	actual, err := workspace.Await(ctx, reference)
	if err != nil || actual != reply {
		t.Fatalf("Await() = %+v, %v", actual, err)
	}

	err = workspace.Remove(reference)
	if err != nil {
		t.Fatal(err)
	}

	_, err = os.Stat(filepath.Dir(reference))
	if !os.IsNotExist(err) {
		t.Fatalf("request remains after cleanup: %v", err)
	}
}

func TestWorkspaceRequestErrors(t *testing.T) {
	t.Parallel()

	ctx := t.Context()

	workspace := openWorkspace(ctx, t, "relais")

	_, err := workspace.Create(ctx, []byte("invalid JSON"))
	if err == nil {
		t.Fatal("invalid JSON accepted")
	}

	entries, err := os.ReadDir(workspace.Directory())
	if err != nil || len(entries) != 0 {
		t.Fatalf("failed request left files: %v, %v", entries, err)
	}

	reference, err := workspace.Create(ctx, []byte(`{"messages":[]}`))
	if err != nil {
		t.Fatal(err)
	}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()

	_, err = workspace.Create(cancelled, []byte("{}"))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Create() = %v", err)
	}

	_, err = workspace.Await(cancelled, reference)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Await() = %v", err)
	}

	err = os.WriteFile(filepath.Join(filepath.Dir(reference), "response.json"), []byte("{"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	_, err = workspace.Await(ctx, reference)
	if err == nil {
		t.Fatal("invalid response accepted")
	}
}

func TestWorkspaceAwaitsReply(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()

	workspace := openWorkspace(ctx, t, "relais")

	reference, err := workspace.Create(ctx, []byte("{}"))
	if err != nil {
		t.Fatal(err)
	}

	reply := domain.Reply{Kind: domain.Text, Content: "answer"}
	written := make(chan error, 1)

	go func() {
		time.Sleep(50 * time.Millisecond)

		written <- (files.ReplyWriter{}).Publish(ctx, filepath.Join(filepath.Dir(reference), "response.json"), reply)
	}()

	result, err := workspace.Await(ctx, reference)
	if err != nil || result != reply {
		t.Fatalf("Await() = %+v, %v", result, err)
	}

	err = <-written
	if err != nil {
		t.Fatal(err)
	}
}

//nolint:ireturn // Tests use the workspace through the public factory port.
func openWorkspace(ctx context.Context, t *testing.T, executable string) application.Workspace {
	t.Helper()

	origin := domain.Origin{SessionID: "test-session", BlockID: "test-block", Agent: "codex", PID: 123}

	workspace, err := files.NewFactory(executable, t.TempDir()).Open(ctx, origin)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		err := workspace.Close()
		if err != nil {
			t.Error(err)
		}
	})

	return workspace
}

func TestReviewLeaseAcrossLaunchers(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	root := t.TempDir()
	first := files.NewFactory("relais", root)
	second := files.NewFactory("relais", root)
	origin := domain.Origin{SessionID: "test-session", BlockID: "test-block", Agent: "codex", PID: 123}

	workspace, err := first.Open(ctx, origin)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = workspace.Close() })

	_, err = second.Open(ctx, origin)
	if !errors.Is(err, application.ErrReviewOpen) {
		t.Fatalf("concurrent review: %v", err)
	}

	other := origin
	other.BlockID = "other-block"

	otherWorkspace, err := second.Open(ctx, other)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = otherWorkspace.Close() })

	err = workspace.Close()
	if err != nil {
		t.Fatal(err)
	}

	next, err := second.Open(ctx, origin)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = next.Close() })
}

func TestReplyWriterCancellationAndMissingDirectory(t *testing.T) {
	t.Parallel()

	writer := files.ReplyWriter{}
	path := filepath.Join(t.TempDir(), "missing", "response.json")
	reply := domain.Reply{Kind: domain.Text, Content: "answer"}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := writer.Publish(ctx, path, reply)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Publish() = %v", err)
	}

	err = writer.Publish(t.Context(), path, reply)
	if err == nil {
		t.Fatal("publish unexpectedly succeeded")
	}
}

func TestAttachedWorkspaceExcludesConcurrentRequests(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	workspace := openWorkspace(ctx, t, "relais")
	other := files.Attach(workspace.Directory(), "relais")

	reference, err := workspace.Create(ctx, []byte(`{"prompt":[]}`))
	if err != nil {
		t.Fatal(err)
	}

	_, err = other.Create(ctx, []byte(`{"prompt":[]}`))
	if !errors.Is(err, application.ErrBusy) {
		t.Fatalf("concurrent request = %v", err)
	}

	err = workspace.Remove(reference)
	if err != nil {
		t.Fatal(err)
	}

	reference, err = other.Create(ctx, []byte(`{"prompt":[]}`))
	if err != nil {
		t.Fatal(err)
	}

	err = other.Remove(reference)
	if err != nil {
		t.Fatal(err)
	}
}
