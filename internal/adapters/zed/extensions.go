package zed

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// UserExtensions returns the location of installed Zed extensions on macOS.
func UserExtensions() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find user home: %w", err)
	}

	return filepath.Join(home, "Library", "Application Support", "Zed", "extensions"), nil
}

func prepareExtensions(ctx context.Context, source, profile string) error {
	entries, err := os.ReadDir(source)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("inspect extensions: %w", err)
	}

	destination := filepath.Join(profile, "extensions")

	err = os.MkdirAll(destination, 0700)
	if err != nil {
		return fmt.Errorf("create extension directory: %w", err)
	}

	var sources []string

	for _, entry := range entries {
		path := filepath.Join(source, entry.Name())

		switch entry.Name() {
		case "installed", "index.json":
			sources = append(sources, path)
		case "work":
			err = os.Symlink(path, filepath.Join(destination, entry.Name()))
			if err != nil {
				return fmt.Errorf("link extension work directory: %w", err)
			}
		}
	}

	if len(sources) == 0 {
		return nil
	}

	args := append([]string{"-cR"}, sources...)
	args = append(args, destination)

	// Copy the extension manifests and index so installations stay isolated.
	//nolint:gosec // The source and destination are local Zed data directories.
	cmd := exec.CommandContext(ctx, "/bin/cp", args...)

	err = cmd.Run()
	if err != nil {
		return fmt.Errorf("clone extensions: %w", err)
	}

	return nil
}
