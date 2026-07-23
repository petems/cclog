package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/petems/claudger/internal/usecase"
)

// Config represents command-line configuration
type Config struct {
	InputPath   string
	OutputPath  string
	IsDirectory bool
	ShowHelp    bool
	IncludeAll  bool
	ShowUUID    bool
	TUIMode     bool
	Recursive   bool
	ShowTitle   bool
	HideTools   bool
	Global      bool
	// Subcommand is the top-level verb ("summarise", ""). Reserved fields
	// for the summarise verb live directly on Config for now.
	Subcommand     string
	SummariseSince string
	SummariseProj  string
	SummariseAPI   bool
	SummariseModel string
}

// ParseArgs parses command-line arguments and returns configuration
func ParseArgs(args []string) (Config, error) {
	config := Config{}

	// Detect subcommand as the first non-flag positional argument.
	if len(args) >= 2 && args[1] == "summarise" {
		return parseSummariseArgs(args[2:])
	}

	hasPathOption := false

	// Check if --path option is used to determine default behavior
	for i := 1; i < len(args); i++ {
		if args[i] == "--path" {
			hasPathOption = true
			break
		}
	}

	// If no arguments provided or --path option is used, enable TUI mode and recursive mode by default
	if len(args) < 2 || hasPathOption {
		config.TUIMode = true
		config.Recursive = true
		// Continue to process default directory setup below
	}

	// Only process arguments if we have them
	if len(args) >= 2 {
		for i := 1; i < len(args); i++ {
			arg := args[i]

			switch arg {
			case "-h", "--help":
				config.ShowHelp = true
				return config, nil
			case "-d", "--directory":
				config.IsDirectory = true
			case "-o", "--output":
				if i+1 >= len(args) {
					return Config{}, fmt.Errorf("output flag requires a value")
				}
				config.OutputPath = args[i+1]
				i++ // Skip next argument as it's the output path
			case "--include-all":
				config.IncludeAll = true
			case "--show-uuid":
				config.ShowUUID = true
			case "--show-title":
				config.ShowTitle = true
			case "--hide-tools":
				config.HideTools = true
			case "-g", "--global":
				config.Global = true
				config.TUIMode = true
			case "--tui":
				config.TUIMode = true
			case "-r", "--recursive":
				config.Recursive = true
				config.TUIMode = true
			case "--path":
				if i+1 >= len(args) {
					return Config{}, fmt.Errorf("path flag requires a value")
				}
				config.InputPath = args[i+1]
				i++ // Skip next argument as it's the input path
			default:
				if config.InputPath == "" {
					config.InputPath = arg
				}
			}
		}
	}

	if config.InputPath == "" && !config.ShowHelp && !config.TUIMode {
		return Config{}, fmt.Errorf("input path is required")
	}

	// Set default directory for TUI mode if no input path specified
	if config.TUIMode && config.InputPath == "" {
		config.InputPath = resolveDefaultTUIDirectory(config.Global)
	}

	return config, nil
}

// parseSummariseArgs parses arguments passed after the "summarise" verb.
func parseSummariseArgs(args []string) (Config, error) {
	cfg := Config{Subcommand: "summarise"}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "-h", "--help":
			cfg.ShowHelp = true
			return cfg, nil
		case "--since":
			if i+1 >= len(args) {
				return Config{}, fmt.Errorf("--since requires a value")
			}
			cfg.SummariseSince = args[i+1]
			i++
		case "--project":
			if i+1 >= len(args) {
				return Config{}, fmt.Errorf("--project requires a value")
			}
			cfg.SummariseProj = args[i+1]
			i++
		case "--api":
			cfg.SummariseAPI = true
		case "--model":
			if i+1 >= len(args) {
				return Config{}, fmt.Errorf("--model requires a value")
			}
			cfg.SummariseModel = args[i+1]
			i++
		case "-o", "--output":
			if i+1 >= len(args) {
				return Config{}, fmt.Errorf("output flag requires a value")
			}
			cfg.OutputPath = args[i+1]
			i++
		case "--hide-tools":
			cfg.HideTools = true
		default:
			return Config{}, fmt.Errorf("unknown flag for summarise: %s", arg)
		}
	}
	return cfg, nil
}

// resolveDefaultTUIDirectory picks the directory the TUI opens when the
// caller did not supply --path or a positional path. Behavior:
//   - global=true → the global project index (~/.claude/projects) — matches
//     upstream cclog.
//   - global=false (default) → the encoded CWD project directory
//     (~/.claude/projects/<encoded-cwd>). If that directory does not exist
//     for the current CWD, fall back to the global view with a one-line
//     stderr hint so the user still gets a working TUI.
func resolveDefaultTUIDirectory(global bool) string {
	globalDir := getGlobalProjectsDir()

	if global {
		if _, err := os.Stat(globalDir); err == nil {
			return globalDir
		}
		return "."
	}

	// CWD-scoped default: derive the encoded project directory and use it if
	// Claude Code has ever recorded a session for the current CWD.
	if scoped, ok := encodedProjectDir(); ok {
		if _, err := os.Stat(scoped); err == nil {
			return scoped
		}
		fmt.Fprintf(os.Stderr, "claudger: no sessions found for CWD (%s); falling back to global view\n", scoped)
	}
	if _, err := os.Stat(globalDir); err == nil {
		return globalDir
	}
	return "."
}

// getGlobalProjectsDir returns the location of Claude Code's global project
// index (~/.claude/projects), falling back to ~/.config/claude/projects when
// the ~/.claude directory does not exist.
func getGlobalProjectsDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	claudeDir := filepath.Join(home, ".claude", "projects")
	if _, err := os.Stat(filepath.Join(home, ".claude")); err == nil {
		return claudeDir
	}
	return filepath.Join(home, ".config", "claude", "projects")
}

// encodedProjectDir returns ~/.claude/projects/<encoded-cwd> — the directory
// Claude Code writes JSONL sessions to for the current working directory.
// The encoding matches Claude Code's convention: replace path separators
// with dashes in the absolute path (e.g. /home/user/cclog → -home-user-cclog).
// Returns ok=false if the CWD or HOME cannot be determined.
func encodedProjectDir() (string, bool) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", false
	}
	abs, err := filepath.Abs(cwd)
	if err != nil {
		return "", false
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", false
	}
	encoded := strings.ReplaceAll(abs, string(os.PathSeparator), "-")
	return filepath.Join(home, ".claude", "projects", encoded), true
}

// RunCommand executes the main command logic
func RunCommand(config Config) (string, error) {
	if config.ShowHelp {
		return GetHelpText(), nil
	}

	if config.TUIMode {
		// TUI mode is handled externally, return empty
		return "", nil
	}

	// Validate input path exists
	if _, err := os.Stat(config.InputPath); os.IsNotExist(err) {
		return "", fmt.Errorf("input path does not exist: %s", config.InputPath)
	}

	opts := usecase.Options{
		IncludeAll: config.IncludeAll,
		ShowUUID:   config.ShowUUID,
		ShowTitle:  config.ShowTitle,
		HideTools:  config.HideTools,
	}

	var markdown string
	var err error
	if config.IsDirectory {
		markdown, err = usecase.GenerateMarkdownFromDirectory(config.InputPath, opts)
		if err != nil {
			return "", fmt.Errorf("failed to parse directory: %w", err)
		}
	} else {
		markdown, err = usecase.GenerateMarkdownFromFile(config.InputPath, opts)
		if err != nil {
			return "", fmt.Errorf("failed to parse file: %w", err)
		}
	}

	// Write output if specified
	if config.OutputPath != "" {
		// Create output directory if it doesn't exist
		outputDir := filepath.Dir(config.OutputPath)
		if outputDir != "." {
			if err := os.MkdirAll(outputDir, 0755); err != nil {
				return "", fmt.Errorf("failed to create output directory: %w", err)
			}
		}

		if err := os.WriteFile(config.OutputPath, []byte(markdown), 0644); err != nil {
			return "", fmt.Errorf("failed to write output file: %w", err)
		}
	}

	return markdown, nil
}

// applyOptionalTitle prefixes the markdown with a top-level title when enabled.
// For multiple logs, it uses the first conversation to extract the title,
// matching the previous behavior.

// GetHelpText returns the help text for the command
func GetHelpText() string {
	return strings.TrimSpace(`
claudger - Claude conversation log viewer, converter, and summariser

USAGE:
    claudger [OPTIONS] [input]
    claudger summarise [OPTIONS]

ARGUMENTS:
    [input]    Path to JSONL file or directory containing JSONL files
               (If no input provided, opens the interactive TUI scoped to
               the current directory's sessions.)

OPTIONS:
    -d, --directory    Treat input as directory (parse all .jsonl files)
    -o, --output FILE  Write output to file instead of stdout
    --include-all      Include all messages (no filtering of empty/system messages)
    --show-uuid        Show UUID metadata for each message
    --show-title       Show conversation title as header
    --hide-tools       Do not render tool_use / tool_result blocks inline
                       (matches upstream cclog output)
    --tui              Open interactive file picker (TUI mode)
    -r, --recursive    Recursively search for .jsonl files and open TUI mode
    --path PATH        Specify directory path for TUI mode
    -g, --global       In TUI mode, browse the full ~/.claude/projects tree
                       instead of the CWD-scoped view
    -h, --help         Show this help message

SUMMARISE OPTIONS:
    --since SPEC       today (midnight), a duration (1d, 3h, 2w), or an
                       RFC3339 timestamp (default: today)
    --project SPEC     cwd (default), global, or an absolute project path
    --api              Call the Anthropic Messages API to generate the summary
                       (requires ANTHROPIC_API_KEY or anthropic.api_key in config)
    --model ID         Override the Anthropic model (default: claude-opus-4-8)
    -o, --output FILE  Write summary to a file

EXAMPLES:
    # TUI scoped to the current project's sessions
    claudger

    # TUI, all sessions across all projects
    claudger --global

    # Convert a single file to stdout (tool calls rendered inline by default)
    claudger conversation.jsonl

    # Match upstream cclog output byte-for-byte
    claudger --hide-tools conversation.jsonl -o output.md

    # Local template digest of today's sessions in this project
    claudger summarise

    # Anthropic-API summary of the last three days across all projects
    claudger summarise --since 3d --project global --api -o ~/notes/recap.md
`)
}
