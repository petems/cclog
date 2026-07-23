package main

import (
	"fmt"
	"os"

	"github.com/petems/claudger/internal/cli"
	"github.com/petems/claudger/internal/config"
)

func main() {
	c, err := cli.ParseArgs(os.Args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintf(os.Stderr, "\nUse 'claudger -h' for help.\n")
		os.Exit(1)
	}

	if c.ShowHelp {
		fmt.Println(cli.GetHelpText())
		return
	}

	if c.Subcommand == "summarise" {
		cfg, _ := config.Load() // missing / malformed config is not fatal here.
		out, err := cli.RunSummarise(c, cfg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		if c.OutputPath == "" {
			fmt.Print(out)
		} else {
			fmt.Printf("Summary written to: %s\n", c.OutputPath)
		}
		return
	}

	if c.TUIMode {
		selectedFile, err := cli.RunTUI(c)
		if err != nil {
			fmt.Fprintf(os.Stderr, "TUI Error: %v\n", err)
			os.Exit(1)
		}

		// If no file selected (user cancelled), exit gracefully
		if selectedFile == "" {
			return
		}

		// Run claudger on the selected file
		newConfig := c
		newConfig.InputPath = selectedFile
		newConfig.TUIMode = false

		// Auto-detect if selection is a directory
		if shouldSetDirectoryFlag(selectedFile) {
			newConfig.IsDirectory = true
		}

		output, err := cli.RunCommand(newConfig)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		if c.OutputPath == "" {
			fmt.Print(output)
		} else {
			fmt.Printf("Output written to: %s\n", c.OutputPath)
		}
		return
	}

	output, err := cli.RunCommand(c)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if c.OutputPath == "" {
		fmt.Print(output)
	} else {
		fmt.Printf("Output written to: %s\n", c.OutputPath)
	}
}

// shouldSetDirectoryFlag checks if the given path is a directory
func shouldSetDirectoryFlag(path string) bool {
	stat, err := os.Stat(path)
	if err != nil {
		return false
	}
	return stat.IsDir()
}
