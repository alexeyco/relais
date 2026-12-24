package rex_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/alexeyco/relais/internal/adapters/rex"
)

func TestExecRunner(t *testing.T) {
	t.Parallel()

	runner := rex.NewExecRunner("/bin/echo")

	output, err := runner.Run(t.Context(), "", "block", "call")
	if err != nil || strings.TrimSpace(string(output)) != "--autostart=false block call" {
		t.Fatalf("Run() = %q, %v", output, err)
	}

	_, err = rex.NewExecRunner("/usr/bin/false").Run(t.Context(), "", "block")
	if err == nil {
		t.Fatal("failed Rex process returned success")
	}
}

func TestExecRunnerCancellationWhileRexIsRunning(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	path := filepath.Join(directory, "rex")

	//nolint:gosec // The intentionally executable fixture belongs to the test.
	err := os.WriteFile(path, []byte("#!/bin/sh\n: > \"${0%/*}/started\"\nexec /bin/sleep 20\n"), 0700)
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	done := make(chan error, 1)

	go func() {
		_, err := rex.NewExecRunner(path).Run(ctx, "", "block", "call")
		done <- err
	}()

	tick := time.NewTicker(5 * time.Millisecond)
	defer tick.Stop()

	for {
		_, err = os.Stat(filepath.Join(directory, "started"))
		if err == nil {
			break
		}

		select {
		case <-tick.C:
		case <-ctx.Done():
			t.Fatal("Rex fixture did not start")
		}
	}

	cancel()

	err = <-done
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled Rex command returned %v", err)
	}
}

func TestFindExecutable(t *testing.T) {
	directory := t.TempDir()

	path := filepath.Join(directory, "rex")

	//nolint:gosec // The intentionally executable fixture belongs to the test.
	err := os.WriteFile(path, []byte("#!/bin/sh\n"), 0700)
	if err != nil {
		t.Fatal(err)
	}

	t.Setenv("PATH", directory)

	found, err := rex.FindExecutable()
	if err != nil || found != path {
		t.Fatalf("FindExecutable() = %q, %v", found, err)
	}
}
