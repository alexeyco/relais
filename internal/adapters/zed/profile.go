package zed

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/alexeyco/relais/internal/application"
	"github.com/tidwall/jsonc"
)

// UserConfig returns the macOS Zed settings directory.
func UserConfig() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find user home: %w", err)
	}

	return filepath.Join(home, ".config", "zed"), nil
}

// Zed settings and keymaps are JSONC. Decode them so that the generated
// overrides replace any existing values rather than creating duplicate keys.
func readJSONC(path string, target any) error {
	//nolint:gosec // Only the user-owned Zed settings and keymap paths are passed here.
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("read configuration: %w", err)
	}

	err = json.Unmarshal(jsonc.ToJSON(data), target)
	if err != nil {
		return fmt.Errorf("decode configuration: %w", err)
	}

	return nil
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("encode configuration: %w", err)
	}

	err = os.WriteFile(path, append(data, '\n'), 0600)
	if err != nil {
		return fmt.Errorf("write configuration: %w", err)
	}

	return nil
}

func object(parent map[string]any, key string) map[string]any {
	if child, ok := parent[key].(map[string]any); ok && child != nil {
		return child
	}

	child := make(map[string]any)
	parent[key] = child

	return child
}

func prepareProfile(input application.EditorInput, originalConfig string) error {
	config := filepath.Join(input.Profile, "config")

	err := os.MkdirAll(config, 0700)
	if err != nil {
		return fmt.Errorf("create profile configuration directory: %w", err)
	}

	settings := make(map[string]any)

	err = readJSONC(filepath.Join(originalConfig, "settings.json"), &settings)
	if err != nil {
		return err
	}

	if settings == nil {
		settings = make(map[string]any)
	}

	settings["on_last_window_closed"] = "quit_app"
	settings["restore_on_startup"] = "none"
	settings["auto_update"] = false
	settings["disable_ai"] = false
	agent := object(settings, "agent")
	agent["enabled"] = true
	// Register the ACP process that reconnects to this review's original agent.
	object(settings, "agent_servers")["Relais"] = map[string]any{
		"type":    "custom",
		"command": input.AgentExecutable,
		"args": []string{
			"acp", "--workspace", input.Profile,
			"--session", input.Origin.SessionID, "--block", input.Origin.BlockID,
			"--agent", input.Origin.Agent, "--pid", strconv.Itoa(input.Origin.PID),
		},
	}

	err = writeJSON(filepath.Join(config, "settings.json"), settings)
	if err != nil {
		return err
	}

	return prepareKeymap(config, originalConfig)
}

func prepareKeymap(config, originalConfig string) error {
	keymap := make([]any, 0, 2)

	err := readJSONC(filepath.Join(originalConfig, "keymap.json"), &keymap)
	if err != nil {
		return err
	}

	keymap = append(keymap,
		map[string]any{
			"context":             "Workspace",
			"use_key_equivalents": true,
			"bindings": map[string]any{
				"cmd-alt-n": []any{"agent::NewExternalAgentThread", map[string]string{"agent": "Relais"}},
			},
		},
		map[string]any{
			"context":             "Editor && mode == full",
			"use_key_equivalents": true,
			"bindings":            map[string]string{"cmd->": "agent::AddSelectionToThread"},
		},
	)

	return writeJSON(filepath.Join(config, "keymap.json"), keymap)
}
