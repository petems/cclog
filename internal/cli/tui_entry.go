package cli

import (
	"fmt"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/petems/claudger/internal/config"
	"github.com/petems/claudger/internal/usecase"
	"github.com/petems/claudger/pkg/filepicker"
)

// RunTUI starts the TUI file picker and returns the selected file. It loads
// the on-disk config once and injects both the renderer and the opener into
// the filepicker package via the SetRenderer / SetOpener seams.
func RunTUI(config Config) (string, error) {
	// Inject renderer so TUI uses the same pipeline as CLI/usecase. Tools
	// render inline by default; --hide-tools flips it off.
	filepicker.SetRenderer(func(path string, includeAll bool) (string, error) {
		opts := usecase.Options{
			IncludeAll: includeAll,
			ShowUUID:   false,
			ShowTitle:  false,
			HideTools:  config.HideTools,
		}
		return usecase.GenerateMarkdownFromPath(path, opts)
	})

	// Inject the opener. A missing / unreadable config file falls back
	// silently to the built-in $EDITOR chain — the TUI is more useful with
	// a broken config than a crashing entry point.
	cfg, err := loadConfigForTUI()
	if err == nil {
		filepicker.SetOpener(func(path string) *exec.Cmd {
			return cfg.OpenerCommand(path)
		})
	}

	// Create and run the TUI model
	model := filepicker.NewModel(config.InputPath, config.Recursive)
	program := tea.NewProgram(model)

	finalModel, err := program.Run()
	if err != nil {
		return "", fmt.Errorf("TUI error: %w", err)
	}

	// Get the selected file
	if m, ok := finalModel.(filepicker.Model); ok {
		selectedFile := m.GetSelectedFile()
		if selectedFile == "" {
			return "", nil // User cancelled, not an error
		}
		return selectedFile, nil
	}

	return "", fmt.Errorf("unexpected model type")
}

func loadConfigForTUI() (*config.Config, error) {
	return config.Load()
}
