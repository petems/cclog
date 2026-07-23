package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/petems/claudger/internal/testutil"
)

func TestParseArgs(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected Config
		wantErr  bool
	}{
		{
			name: "single file input",
			args: []string{"cclog", "/path/to/file.jsonl"},
			expected: Config{
				InputPath:   "/path/to/file.jsonl",
				OutputPath:  "",
				IsDirectory: false,
			},
			wantErr: false,
		},
		{
			name: "directory input",
			args: []string{"cclog", "-d", "/path/to/dir"},
			expected: Config{
				InputPath:   "/path/to/dir",
				OutputPath:  "",
				IsDirectory: true,
			},
			wantErr: false,
		},
		{
			name: "file with output",
			args: []string{"cclog", "/path/to/file.jsonl", "-o", "output.md"},
			expected: Config{
				InputPath:   "/path/to/file.jsonl",
				OutputPath:  "output.md",
				IsDirectory: false,
			},
			wantErr: false,
		},
		{
			name: "no arguments - should enable TUI mode and recursive mode by default",
			args: []string{"cclog"},
			expected: Config{
				TUIMode:   true,
				Recursive: true,
			},
			wantErr: false,
		},
		{
			name: "help flag",
			args: []string{"cclog", "-h"},
			expected: Config{
				ShowHelp: true,
			},
			wantErr: false,
		},
		{
			name: "include all flag",
			args: []string{"cclog", "/path/to/file.jsonl", "--include-all"},
			expected: Config{
				InputPath:   "/path/to/file.jsonl",
				OutputPath:  "",
				IsDirectory: false,
				IncludeAll:  true,
			},
			wantErr: false,
		},
		{
			name: "explicit TUI mode",
			args: []string{"cclog", "--tui"},
			expected: Config{
				TUIMode: true,
			},
			wantErr: false,
		},
		{
			name: "TUI mode with path",
			args: []string{"cclog", "--tui", "/path/to/logs"},
			expected: Config{
				InputPath: "/path/to/logs",
				TUIMode:   true,
			},
			wantErr: false,
		},
		{
			name: "recursive flag",
			args: []string{"cclog", "--recursive", "/path/to/logs"},
			expected: Config{
				InputPath: "/path/to/logs",
				Recursive: true,
				TUIMode:   true,
			},
			wantErr: false,
		},
		{
			name: "recursive and TUI mode combined",
			args: []string{"cclog", "--recursive", "--tui"},
			expected: Config{
				Recursive: true,
				TUIMode:   true,
			},
			wantErr: false,
		},
		{
			name: "recursive flag alone should enable TUI mode",
			args: []string{"cclog", "--recursive"},
			expected: Config{
				Recursive: true,
				TUIMode:   true,
			},
			wantErr: false,
		},
		{
			name: "short recursive flag alone should enable TUI mode",
			args: []string{"cclog", "-r"},
			expected: Config{
				Recursive: true,
				TUIMode:   true,
			},
			wantErr: false,
		},
		{
			name: "recursive with path should enable TUI mode",
			args: []string{"cclog", "--recursive", "/path/to/logs"},
			expected: Config{
				InputPath: "/path/to/logs",
				Recursive: true,
				TUIMode:   true,
			},
			wantErr: false,
		},
		{
			name: "path option should set input path",
			args: []string{"cclog", "--path", "/custom/path"},
			expected: Config{
				InputPath: "/custom/path",
				TUIMode:   true,
				Recursive: true,
			},
			wantErr: false,
		},
		{
			name:     "path option without value should return error",
			args:     []string{"cclog", "--path"},
			expected: Config{},
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config, err := ParseArgs(tt.args)

			gotErr := err != nil
			testutil.Diff(t, tt.wantErr, gotErr)

			if !tt.wantErr {
				opts := []cmp.Option{}
				// For TUI mode tests, we don't check InputPath if expected is empty
				if tt.expected.InputPath == "" {
					opts = append(opts, cmpopts.IgnoreFields(Config{}, "InputPath"))
				}
				testutil.Diff(t, tt.expected, config, opts...)
			}
		})
	}
}

func TestRunCommand(t *testing.T) {
	// Create a temporary test file
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.jsonl")

	testContent := `{"type":"user","message":{"role":"user","content":"test"},"timestamp":"2025-07-06T05:01:29.618Z","uuid":"test-uuid"}
{"type":"assistant","message":{"role":"assistant","content":[{"type":"text","text":"response"}]},"timestamp":"2025-07-06T05:01:30.618Z","uuid":"test-uuid-2"}`

	err := os.WriteFile(testFile, []byte(testContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	config := Config{
		InputPath:   testFile,
		OutputPath:  "",
		IsDirectory: false,
	}

	output, err := RunCommand(config)
	if err != nil {
		t.Fatalf("RunCommand failed: %v", err)
	}

	if !strings.Contains(output, "# Conversation Log") {
		t.Error("Output should contain conversation log header")
	}

	if !strings.Contains(output, "test") {
		t.Error("Output should contain test message content")
	}

	if !strings.Contains(output, "response") {
		t.Error("Output should contain response message content")
	}
}

func TestRunCommandWithDirectory(t *testing.T) {
	// Create a temporary directory with test files
	tempDir := t.TempDir()
	testFile1 := filepath.Join(tempDir, "test1.jsonl")
	testFile2 := filepath.Join(tempDir, "test2.jsonl")

	testContent := `{"type":"user","message":{"role":"user","content":"test1"},"timestamp":"2025-07-06T05:01:29.618Z","uuid":"test-uuid"}`

	err := os.WriteFile(testFile1, []byte(testContent), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file 1: %v", err)
	}

	testContent2 := `{"type":"user","message":{"role":"user","content":"test2"},"timestamp":"2025-07-06T05:01:29.618Z","uuid":"test-uuid"}`
	err = os.WriteFile(testFile2, []byte(testContent2), 0644)
	if err != nil {
		t.Fatalf("Failed to create test file 2: %v", err)
	}

	config := Config{
		InputPath:   tempDir,
		OutputPath:  "",
		IsDirectory: true,
	}

	output, err := RunCommand(config)
	if err != nil {
		t.Fatalf("RunCommand failed: %v", err)
	}

	if !strings.Contains(output, "# Claude Conversation Logs") {
		t.Error("Output should contain multiple conversations header")
	}

	if !strings.Contains(output, "test1") {
		t.Error("Output should contain content from test1")
	}

	if !strings.Contains(output, "test2") {
		t.Error("Output should contain content from test2")
	}
}

func TestRunCommand_ShowTitle_Single(t *testing.T) {
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "titled.jsonl")

	// First user message content should become title
	testContent := `{"type":"user","message":{"role":"user","content":"hello world"},"timestamp":"2025-07-06T05:01:29.618Z","uuid":"u1"}`
	if err := os.WriteFile(testFile, []byte(testContent), 0644); err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}

	cfg := Config{InputPath: testFile, ShowTitle: true}
	out, err := RunCommand(cfg)
	if err != nil {
		t.Fatalf("RunCommand failed: %v", err)
	}

	if !strings.HasPrefix(out, "# hello world\n\n") {
		t.Fatalf("expected markdown to start with title, got: %q", out[:min(40, len(out))])
	}
}

func TestRunCommand_ShowTitle_Directory(t *testing.T) {
	tempDir := t.TempDir()
	f1 := filepath.Join(tempDir, "a.jsonl")
	f2 := filepath.Join(tempDir, "b.jsonl")

	// Directory: title taken from first log after filtering; use f1
	c1 := `{"type":"user","message":{"role":"user","content":"dir-title"},"timestamp":"2025-07-06T05:01:29.618Z","uuid":"u1"}`
	c2 := `{"type":"user","message":{"role":"user","content":"other"},"timestamp":"2025-07-06T05:01:30.618Z","uuid":"u2"}`

	if err := os.WriteFile(f1, []byte(c1), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f2, []byte(c2), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := Config{InputPath: tempDir, IsDirectory: true, ShowTitle: true}
	out, err := RunCommand(cfg)
	if err != nil {
		t.Fatalf("RunCommand failed: %v", err)
	}

	if !strings.HasPrefix(out, "# dir-title\n\n") {
		t.Fatalf("expected directory markdown to start with title, got: %q", out[:min(40, len(out))])
	}
}

// helper: safe substring length for error messages
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestGetGlobalProjectsDir(t *testing.T) {
	dir := getGlobalProjectsDir()

	// Should contain either .claude/projects or .config/claude/projects
	hasClaudeProjects := strings.Contains(dir, ".claude/projects")
	hasConfigClaudeProjects := strings.Contains(dir, ".config/claude/projects")

	if !hasClaudeProjects && !hasConfigClaudeProjects {
		t.Errorf("Global projects dir should contain '.claude/projects' or '.config/claude/projects', got: %s", dir)
	}

	// Should be an absolute path
	testutil.True(t, filepath.IsAbs(dir))
}

func TestGetGlobalProjectsDir_ValidPath(t *testing.T) {
	dir := getGlobalProjectsDir()

	// Should be a valid path format
	testutil.Diff(t, false, dir == "")

	// Should end with projects
	testutil.True(t, strings.HasSuffix(dir, "projects"))
}

func TestGetGlobalProjectsDir_FallbackBehavior(t *testing.T) {
	// Create a temporary directory to simulate user home
	tempHome := t.TempDir()
	t.Setenv("HOME", tempHome)

	// Test case 1: When .claude directory exists, it should be preferred
	claudeDir := filepath.Join(tempHome, ".claude")
	if err := os.MkdirAll(claudeDir, 0755); err != nil {
		t.Fatalf("Failed to create .claude directory: %v", err)
	}

	result := getGlobalProjectsDir()
	expected := filepath.Join(tempHome, ".claude", "projects")
	testutil.Diff(t, expected, result)

	// Test case 2: When .claude directory doesn't exist, should fallback to .config/claude
	os.RemoveAll(claudeDir)
	result = getGlobalProjectsDir()
	expected = filepath.Join(tempHome, ".config", "claude", "projects")
	testutil.Diff(t, expected, result)
}

func TestEncodedProjectDir(t *testing.T) {
	tempHome := t.TempDir()
	t.Setenv("HOME", tempHome)

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	got, ok := encodedProjectDir()
	testutil.True(t, ok)
	encoded := strings.ReplaceAll(cwd, string(os.PathSeparator), "-")
	want := filepath.Join(tempHome, ".claude", "projects", encoded)
	testutil.Diff(t, want, got)
}

func TestResolveDefaultTUIDirectory_CWDPrefersScoped(t *testing.T) {
	tempHome := t.TempDir()
	t.Setenv("HOME", tempHome)

	scoped, ok := encodedProjectDir()
	testutil.True(t, ok)
	if err := os.MkdirAll(scoped, 0755); err != nil {
		t.Fatalf("Failed to create scoped dir: %v", err)
	}

	got := resolveDefaultTUIDirectory(false)
	testutil.Diff(t, scoped, got)
}

func TestResolveDefaultTUIDirectory_GlobalIgnoresScoped(t *testing.T) {
	tempHome := t.TempDir()
	t.Setenv("HOME", tempHome)

	// Populate BOTH the scoped and global dirs; --global must ignore scoped.
	scoped, _ := encodedProjectDir()
	_ = os.MkdirAll(scoped, 0755)
	global := filepath.Join(tempHome, ".claude", "projects")
	_ = os.MkdirAll(global, 0755)

	got := resolveDefaultTUIDirectory(true)
	testutil.Diff(t, global, got)
}

func TestParseArgs_HideTools(t *testing.T) {
	cfg, err := ParseArgs([]string{"claudger", "--hide-tools", "some.jsonl"})
	testutil.Diff(t, false, err != nil)
	testutil.True(t, cfg.HideTools)
}

func TestParseArgs_Global(t *testing.T) {
	cfg, err := ParseArgs([]string{"claudger", "--global"})
	testutil.Diff(t, false, err != nil)
	testutil.True(t, cfg.Global)
	testutil.True(t, cfg.TUIMode)
}

func TestParseArgs_SummariseSubcommand(t *testing.T) {
	cfg, err := ParseArgs([]string{"claudger", "summarise", "--since", "1d", "--api", "--model", "claude-opus-4-8", "-o", "/tmp/out.md"})
	testutil.Diff(t, false, err != nil)
	testutil.Diff(t, "summarise", cfg.Subcommand)
	testutil.Diff(t, "1d", cfg.SummariseSince)
	testutil.True(t, cfg.SummariseAPI)
	testutil.Diff(t, "claude-opus-4-8", cfg.SummariseModel)
	testutil.Diff(t, "/tmp/out.md", cfg.OutputPath)
}
