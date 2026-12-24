package zed_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/alexeyco/relais/internal/adapters/zed"
	"github.com/alexeyco/relais/internal/application"
	"github.com/alexeyco/relais/internal/domain"
)

func TestPrepareProfile(t *testing.T) {
	t.Parallel()

	original := t.TempDir()

	originalSettings := `{
		// Preserve editor preferences.
		"theme": "One Dark",
		"agent": {"inline_assistant_model": {"provider":"other","model":"old"},},
	}`

	err := os.WriteFile(filepath.Join(original, "settings.json"), []byte(originalSettings), 0600)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(original, "keymap.json"), []byte(`[
		{"context":"Workspace","bindings":{"cmd-k":"zed::OpenKeymap"}},
	]`), 0600)
	if err != nil {
		t.Fatal(err)
	}

	profile := t.TempDir()

	editor := zed.NewEditor(original, t.TempDir())

	err = editor.Run(t.Context(), application.EditorInput{
		Executable:      "/usr/bin/true",
		Project:         t.TempDir(),
		Profile:         profile,
		AgentExecutable: "/bin/relais",
		Origin:          domain.Origin{SessionID: "test-session", BlockID: "test-block", Agent: "codex", PID: 123},
	})
	if err != nil {
		t.Fatal(err)
	}

	var settings map[string]any

	settingsData := readFixture(t, filepath.Join(profile, "config", "settings.json"))

	err = json.Unmarshal(settingsData, &settings)
	if err != nil {
		t.Fatal(err)
	}

	if settings["theme"] != "One Dark" || settings["on_last_window_closed"] != "quit_app" || settings["auto_update"] != false {
		t.Fatalf("unexpected settings: %v", settings)
	}

	server := getObject(t, getObject(t, settings, "agent_servers"), "Relais")

	wantArgs := []any{"acp", "--workspace", profile, "--session", "test-session", "--block", "test-block", "--agent", "codex", "--pid", "123"}
	if server["type"] != "custom" || server["command"] != "/bin/relais" || !reflect.DeepEqual(server["args"], wantArgs) {
		t.Fatalf("wrong ACP agent: %v", server)
	}

	var keymap []struct {
		Bindings map[string]any `json:"bindings"`
	}

	data := readFixture(t, filepath.Join(profile, "config", "keymap.json"))

	err = json.Unmarshal(data, &keymap)
	if err != nil {
		t.Fatal(err)
	}

	wantNewThread := []any{"agent::NewExternalAgentThread", map[string]any{"agent": "Relais"}}
	if len(keymap) != 3 || !reflect.DeepEqual(keymap[1].Bindings["cmd-alt-n"], wantNewThread) ||
		keymap[2].Bindings["cmd->"] != "agent::AddSelectionToThread" {
		t.Fatalf("unexpected keymap: %v", keymap)
	}

	unchanged := readFixture(t, filepath.Join(original, "settings.json"))
	if string(unchanged) != originalSettings {
		t.Error("the user's settings were modified")
	}
}

func readFixture(t *testing.T, path string) []byte {
	t.Helper()

	//nolint:gosec // All fixture paths are constructed within t.TempDir.
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return data
}

func getObject(t *testing.T, parent map[string]any, key string) map[string]any {
	t.Helper()

	child, ok := parent[key].(map[string]any)
	if !ok {
		t.Fatalf("%s is not an object", key)
	}

	return child
}

func TestEditorWithoutUserSettings(t *testing.T) {
	t.Parallel()

	profile := t.TempDir()
	editor := zed.NewEditor(t.TempDir(), filepath.Join(t.TempDir(), "extensions"))
	input := application.EditorInput{
		Executable:      "/usr/bin/true",
		Project:         t.TempDir(),
		Profile:         profile,
		AgentExecutable: "/bin/relais",
		Origin:          domain.Origin{SessionID: "test-session", BlockID: "test-block", Agent: "codex", PID: 123},
	}

	err := editor.Run(t.Context(), input)
	if err != nil {
		t.Fatal(err)
	}

	_, err = os.Stat(filepath.Join(profile, "config", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
}

func TestEditorConfigurationAndProcessErrors(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name, file, content, executable string
	}{
		{"invalid settings", "settings.json", "{", "/usr/bin/true"},
		{"invalid keymap", "keymap.json", "[", "/usr/bin/true"},
		{"process failure", "", "", "/usr/bin/false"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			config := t.TempDir()
			if tt.file != "" {
				err := os.WriteFile(filepath.Join(config, tt.file), []byte(tt.content), 0600)
				if err != nil {
					t.Fatal(err)
				}
			}

			editor := zed.NewEditor(config, t.TempDir())
			input := application.EditorInput{
				Executable:      tt.executable,
				Project:         t.TempDir(),
				Profile:         t.TempDir(),
				AgentExecutable: "/bin/relais",
				Origin:          domain.Origin{SessionID: "test-session", BlockID: "test-block", Agent: "codex", PID: 123},
			}

			err := editor.Run(t.Context(), input)
			if err == nil {
				t.Fatal("invalid review started")
			}
		})
	}
}

func TestUserConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	config, err := zed.UserConfig()
	if err != nil || config != filepath.Join(home, ".config", "zed") {
		t.Fatalf("UserConfig() = %q, %v", config, err)
	}
}

func TestEditorCopiesInstalledExtensions(t *testing.T) {
	t.Parallel()

	extensions := t.TempDir()
	installed := filepath.Join(extensions, "installed", "example")

	err := os.MkdirAll(installed, 0700)
	if err != nil {
		t.Fatal(err)
	}

	err = os.WriteFile(filepath.Join(installed, "extension.toml"), []byte("id = 'example'\n"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	index := filepath.Join(extensions, "index.json")

	err = os.WriteFile(index, []byte("{}\n"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	profile := t.TempDir()
	editor := zed.NewEditor(t.TempDir(), extensions)

	err = editor.Run(t.Context(), application.EditorInput{
		Executable: "/usr/bin/true",
		Project:    t.TempDir(),
		Profile:    profile,
	})
	if err != nil {
		t.Fatal(err)
	}

	copyPath := filepath.Join(profile, "extensions", "installed", "example", "extension.toml")
	if string(readFixture(t, copyPath)) != "id = 'example'\n" {
		t.Fatal("installed extension was not copied")
	}

	indexCopy := filepath.Join(profile, "extensions", "index.json")
	if string(readFixture(t, indexCopy)) != "{}\n" {
		t.Fatal("extension index was not copied")
	}

	err = os.WriteFile(copyPath, []byte("updated"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	if string(readFixture(t, filepath.Join(installed, "extension.toml"))) != "id = 'example'\n" {
		t.Fatal("review modified the global extension")
	}
}

func TestEditorSharesExtensionWork(t *testing.T) {
	t.Parallel()

	extensions := t.TempDir()
	work := filepath.Join(extensions, "work")

	err := os.Mkdir(work, 0700)
	if err != nil {
		t.Fatal(err)
	}

	profile := t.TempDir()
	editor := zed.NewEditor(t.TempDir(), extensions)

	err = editor.Run(t.Context(), application.EditorInput{
		Executable: "/usr/bin/true",
		Project:    t.TempDir(),
		Profile:    profile,
	})
	if err != nil {
		t.Fatal(err)
	}

	link := filepath.Join(profile, "extensions", "work")

	target, err := os.Readlink(link)
	if err != nil || target != work {
		t.Fatalf("work link points to %q, want %q: %v", target, work, err)
	}

	err = os.WriteFile(filepath.Join(link, "language-server"), []byte("cached"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	err = os.RemoveAll(profile)
	if err != nil {
		t.Fatal(err)
	}

	if string(readFixture(t, filepath.Join(work, "language-server"))) != "cached" {
		t.Fatal("shared work disappeared after removing the profile")
	}
}
