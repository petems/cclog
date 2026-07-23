package cli

import (
	"testing"

	"github.com/petems/claudger/internal/testutil"
)

func TestParseArgs_TUIMode(t *testing.T) {
	args := []string{"cclog", "--tui"}
	config, err := ParseArgs(args)

	testutil.Diff(t, false, err != nil)
	testutil.True(t, config.TUIMode)
}

func TestParseArgs_TUIModeWithDirectory(t *testing.T) {
	args := []string{"cclog", "--tui", "/path/to/logs"}
	config, err := ParseArgs(args)

	testutil.Diff(t, false, err != nil)
	testutil.True(t, config.TUIMode)
	testutil.Diff(t, "/path/to/logs", config.InputPath)
}

func TestParseArgs_TUIModeDefaultDirectory(t *testing.T) {
	args := []string{"cclog", "--tui"}
	config, err := ParseArgs(args)

	testutil.Diff(t, false, err != nil)
	// InputPath resolves via resolveDefaultTUIDirectory — accept the encoded
	// CWD project dir, the global fallback, or the last-resort ".".
	scoped, _ := encodedProjectDir()
	global := getGlobalProjectsDir()
	testutil.True(t, config.InputPath == scoped || config.InputPath == global || config.InputPath == ".")
}

func TestRunCommand_TUIMode(t *testing.T) {
	config := Config{
		TUIMode:   true,
		InputPath: ".",
	}

	// This should return empty string and no error for TUI mode
	// since TUI mode is handled differently
	output, err := RunCommand(config)

	testutil.Diff(t, false, err != nil)
	testutil.Diff(t, "", output)
}
