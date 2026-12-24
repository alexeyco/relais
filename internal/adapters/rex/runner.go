package rex

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

var errRexNotFound = errors.New("rex executable not found")

// ExecRunner invokes Rex with a bounded command timeout.
type ExecRunner struct {
	executable string
}

// NewExecRunner binds the resolved Rex executable.
func NewExecRunner(executable string) *ExecRunner {
	return &ExecRunner{executable: executable}
}

// Run executes a Rex command and captures its standard output.
func (r *ExecRunner) Run(ctx context.Context, input string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	//nolint:gosec // The resolved Rex executable receives explicit local arguments without a shell.
	cmd := exec.CommandContext(ctx, r.executable, append([]string{"--autostart=false"}, args...)...)
	cmd.Stdin = strings.NewReader(input)

	output, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}

		return nil, fmt.Errorf("rex %s: %w", args[0], err)
	}

	return output, nil
}

// FindExecutable resolves Rex from PATH or its installed macOS locations.
func FindExecutable() (string, error) {
	path, err := exec.LookPath("rex")
	if err == nil {
		return path, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find user home: %w", err)
	}

	candidates := []string{
		filepath.Join(home, "Library/Application Support/com.superlogical.rex/RexServer/Versions/Current",
			"Rex Server.app/Contents/MacOS/rex"),
		"/Applications/Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS/rex",
		"/usr/local/bin/rex",
		"/opt/homebrew/bin/rex",
	}
	for _, path := range candidates {
		info, err := os.Stat(path)
		if err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
			return path, nil
		}
	}

	return "", errRexNotFound
}
