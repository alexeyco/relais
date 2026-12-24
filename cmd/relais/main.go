// Command relais wires the review and reply use cases to their adapters.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/alexeyco/relais/internal/adapters/acp"
	"github.com/alexeyco/relais/internal/adapters/cli"
	"github.com/alexeyco/relais/internal/adapters/files"
	"github.com/alexeyco/relais/internal/adapters/rex"
	"github.com/alexeyco/relais/internal/adapters/zed"
	"github.com/alexeyco/relais/internal/application"
)

func main() {
	err := run(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "relais:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	command, err := cli.Parse(args, os.Stdin, os.Stderr, zed.DefaultExecutable)
	if err != nil {
		return fmt.Errorf("parse command: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if command.Reply != nil {
		err = command.Execute(ctx, nil, application.NewSubmitReply(files.ReplyWriter{}))
		if err != nil {
			return fmt.Errorf("relais reply: %w", err)
		}

		return nil
	}

	rexPath, err := rex.FindExecutable()
	if err != nil {
		return fmt.Errorf("find rex: %w", err)
	}

	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve relais executable: %w", err)
	}

	if command.ACP != nil {
		requests := files.Attach(command.ACP.Workspace, executable)
		agent := rex.NewAgent(rex.NewExecRunner(rexPath))
		assistant := application.NewAgentExchange(requests, agent, command.ACP.Origin, 15*time.Minute)
		acp.Serve(ctx, assistant, os.Stdin, os.Stdout)

		return nil
	}

	configDir, err := zed.UserConfig()
	if err != nil {
		return fmt.Errorf("find zed config: %w", err)
	}

	extensionsDir, err := zed.UserExtensions()
	if err != nil {
		return fmt.Errorf("find Zed extensions: %w", err)
	}

	review := application.NewReview(
		files.NewFactory(executable, ""),
		zed.NewEditor(configDir, extensionsDir),
		executable,
	)

	err = command.Execute(ctx, review, nil)
	if err != nil {
		return fmt.Errorf("start relais review: %w", err)
	}

	return nil
}
