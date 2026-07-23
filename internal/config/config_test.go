package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/petems/claudger/internal/testutil"
)

func TestLoadFrom_MissingFileReturnsZeroConfig(t *testing.T) {
	dir := t.TempDir()
	cfg, err := LoadFrom(filepath.Join(dir, "does-not-exist.toml"))
	testutil.Diff(t, false, err != nil)
	if cfg == nil {
		t.Fatal("cfg should be non-nil")
	}
	testutil.Diff(t, "", cfg.Opener)
	testutil.Diff(t, 0, len(cfg.OpenerArgs))
}

func TestLoadFrom_ParsesFullDocument(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	body := `opener = "code"
opener_args = ["--wait", "--reuse-window"]

[summarise]
default_since = "1d"
default_project = "cwd"

[anthropic]
api_key = "sk-ant-test"
model = "claude-opus-4-8"
`
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	cfg, err := LoadFrom(path)
	testutil.Diff(t, false, err != nil)
	testutil.Diff(t, "code", cfg.Opener)
	testutil.Diff(t, []string{"--wait", "--reuse-window"}, cfg.OpenerArgs)
	testutil.Diff(t, "1d", cfg.Summarise.DefaultSince)
	testutil.Diff(t, "cwd", cfg.Summarise.DefaultProject)
	testutil.Diff(t, "sk-ant-test", cfg.Anthropic.APIKey)
	testutil.Diff(t, "claude-opus-4-8", cfg.Anthropic.Model)
}

func TestLoadFrom_MalformedTOMLReturnsError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.toml")
	if err := os.WriteFile(path, []byte("this is = not = toml"), 0644); err != nil {
		t.Fatal(err)
	}
	_, err := LoadFrom(path)
	testutil.True(t, err != nil)
}

func TestOpenerCommand_UsesConfiguredOpener(t *testing.T) {
	cfg := &Config{
		Opener:     "code",
		OpenerArgs: []string{"--wait"},
	}
	cmd := cfg.OpenerCommand("/tmp/out.md")
	if cmd == nil {
		t.Fatal("expected non-nil command")
	}
	// exec.Command uses LookPath, so Path may differ from Args[0]; check
	// Args (the argv the child sees) rather than Path.
	want := []string{"code", "--wait", "/tmp/out.md"}
	testutil.Diff(t, want, cmd.Args)
}

func TestOpenerCommand_FallsBackToEditorEnv(t *testing.T) {
	t.Setenv("EDITOR", "cat")
	t.Setenv("VISUAL", "")

	cfg := &Config{}
	cmd := cfg.OpenerCommand("/tmp/out.md")
	if cmd == nil {
		t.Fatal("expected non-nil command from EDITOR fallback")
	}
	testutil.Diff(t, []string{"cat", "/tmp/out.md"}, cmd.Args)
}

func TestOpenerCommand_NilReceiverStillFallsBack(t *testing.T) {
	t.Setenv("EDITOR", "cat")
	var cfg *Config
	cmd := cfg.OpenerCommand("/tmp/out.md")
	if cmd == nil {
		t.Fatal("expected non-nil command from EDITOR fallback with nil receiver")
	}
	testutil.Diff(t, []string{"cat", "/tmp/out.md"}, cmd.Args)
}
