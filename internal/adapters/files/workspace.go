package files

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alexeyco/relais/internal/application"
	"github.com/alexeyco/relais/internal/domain"
)

// Factory creates a private workspace for each review.
type Factory struct {
	executable string
	root       string
}

// NewFactory configures the executable referenced by agent handoffs and their temporary root.
func NewFactory(executable, root string) *Factory {
	return &Factory{executable: executable, root: root}
}

// Open allocates a temporary directory owned by the review.
//
//nolint:ireturn // Implements the application's workspace factory port.
func (f *Factory) Open(ctx context.Context, origin domain.Origin) (application.Workspace, error) {
	err := ctx.Err()
	if err != nil {
		return nil, fmt.Errorf("open workspace: %w", err)
	}

	root := f.root
	if root == "" {
		root = os.TempDir()
	}

	originLock, err := lockOrigin(root, origin)
	if err != nil {
		return nil, err
	}

	directory, err := os.MkdirTemp(root, "relais-")
	if err != nil {
		return nil, errors.Join(fmt.Errorf("create workspace: %w", err), originLock.Close())
	}

	return &workspace{directory: directory, executable: f.executable, originLock: originLock}, nil
}

// Attach opens the request store of an existing review without taking ownership of it.
//
//nolint:ireturn // Implements the request store port.
func Attach(directory, executable string) application.RequestStore {
	return &workspace{directory: directory, executable: executable}
}

type workspace struct {
	directory  string
	executable string
	lock       *os.File
	originLock *os.File
}

func (w *workspace) Directory() string {
	return w.directory
}

func (w *workspace) Close() error {
	err := errors.Join(w.release(), os.RemoveAll(w.directory))
	if w.originLock != nil {
		err = errors.Join(err, w.originLock.Close())
		w.originLock = nil
	}

	if err != nil {
		return fmt.Errorf("remove workspace: %w", err)
	}

	return nil
}

type agentRequest struct {
	Instructions string          `json:"instructions"`
	Request      json.RawMessage `json:"request"`
}

func (w *workspace) Create(ctx context.Context, payload []byte) (reference string, err error) {
	err = ctx.Err()
	if err != nil {
		return "", fmt.Errorf("create request: %w", err)
	}

	err = w.acquire()
	if err != nil {
		return "", err
	}

	defer func() {
		if err != nil {
			err = errors.Join(err, w.release())
		}
	}()

	directory, err := os.MkdirTemp(w.directory, "request-")
	if err != nil {
		return "", fmt.Errorf("create request directory: %w", err)
	}

	reference = filepath.Join(directory, "request.json")
	handoff := agentRequest{
		Instructions: agentInstructions(w.executable, responsePath(reference)),
		Request:      payload,
	}

	data, err := json.MarshalIndent(handoff, "", "  ")
	if err == nil {
		err = os.WriteFile(reference, append(data, '\n'), 0600)
	}

	if err != nil {
		return "", errors.Join(err, os.RemoveAll(directory))
	}

	return reference, nil
}

func (w *workspace) Await(ctx context.Context, reference string) (domain.Reply, error) {
	ticker := time.NewTicker(150 * time.Millisecond)
	defer ticker.Stop()

	for {
		data, err := os.ReadFile(responsePath(reference))
		if err == nil {
			var result replyFile

			err := json.Unmarshal(data, &result)
			if err != nil {
				return domain.Reply{}, fmt.Errorf("invalid agent response: %w", err)
			}

			return domain.Reply{Kind: result.Kind, Content: result.Content}, nil
		}

		if !errors.Is(err, os.ErrNotExist) {
			return domain.Reply{}, fmt.Errorf("read reply: %w", err)
		}

		select {
		case <-ctx.Done():
			return domain.Reply{}, fmt.Errorf("waiting for agent response: %w", ctx.Err())
		case <-ticker.C:
		}
	}
}

func (w *workspace) Remove(reference string) error {
	err := errors.Join(os.RemoveAll(filepath.Dir(reference)), w.release())
	if err != nil {
		return fmt.Errorf("remove request: %w", err)
	}

	return nil
}

// A review can have several ACP subprocesses. Lock the workspace directory
// until the request is removed, so they cannot submit to the same Rex block.
func (w *workspace) acquire() error {
	lock, err := os.Open(w.directory)
	if err != nil {
		return fmt.Errorf("open request lock: %w", err)
	}

	err = tryLock(lock, application.ErrBusy)
	if err != nil {
		return err
	}

	w.lock = lock

	return nil
}

func (w *workspace) release() error {
	if w.lock == nil {
		return nil
	}

	err := w.lock.Close()
	w.lock = nil

	if err != nil {
		return fmt.Errorf("release request lock: %w", err)
	}

	return nil
}

func responsePath(reference string) string {
	return filepath.Join(filepath.Dir(reference), "response.json")
}

func agentInstructions(executable, response string) string {
	command := shellQuote(executable) + " reply --response " + shellQuote(response)

	return fmt.Sprintf(`Read request.prompt for the user's instruction and context from the Zed Agent Panel.
Use your current agent session context. Handle the request as you would a normal user message,
including editing project files if requested. Read linked files or ranges as needed.
Send your answer back to Zed by executing this command with the text on standard input
(for example via a quoted heredoc):

%s --kind text

Once the command succeeds, the answer is available inside Zed.
`, command)
}

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\"'\"'") + "'"
}
