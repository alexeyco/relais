// Package zed prepares and launches an isolated editor process for a review.
package zed

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/alexeyco/relais/internal/application"
)

// DefaultExecutable is the standard installed macOS Zed executable.
const DefaultExecutable = "/Applications/Zed.app/Contents/MacOS/zed"

// Editor builds a temporary profile from the user configuration and launches Zed.
type Editor struct {
	configDirectory     string
	extensionsDirectory string
}

// NewEditor configures the source directory for personal settings.
func NewEditor(configDirectory, extensionsDirectory string) *Editor {
	return &Editor{configDirectory: configDirectory, extensionsDirectory: extensionsDirectory}
}

// Run configures the profile and waits for the dedicated editor process to exit.
func (e *Editor) Run(ctx context.Context, input application.EditorInput) error {
	err := prepareProfile(input, e.configDirectory)
	if err != nil {
		return fmt.Errorf("prepare Zed profile: %w", err)
	}

	err = prepareExtensions(ctx, e.extensionsDirectory, input.Profile)
	if err != nil {
		return fmt.Errorf("prepare Zed extensions: %w", err)
	}

	//nolint:gosec // The launcher selects the editor executable and passes arguments without a shell.
	cmd := exec.CommandContext(ctx, input.Executable, "--user-data-dir", input.Profile, input.Project)
	cmd.Dir = input.Project

	cmd.Env = append(os.Environ(), "ZED_STATELESS=1")
	cmd.Stdout = os.Stdout

	cmd.Stderr = os.Stderr

	err = cmd.Start()
	if err != nil {
		return fmt.Errorf("start zed: %w", err)
	}

	if filepath.Base(input.Executable) == "zed" {
		fullscreenCtx, cancel := context.WithCancel(ctx)
		defer cancel()

		go func() {
			err := enterFullscreen(fullscreenCtx, cmd.Process.Pid)
			if err != nil && fullscreenCtx.Err() == nil {
				fmt.Fprintln(os.Stderr, err)
			}
		}()
	}

	err = cmd.Wait()
	if err != nil && ctx.Err() == nil {
		return fmt.Errorf("zed: %w", err)
	}

	return nil
}
