package filepicker

import "os/exec"

// Renderer defines a function that renders a given path to Markdown.
// includeAll corresponds to the CLI/TUI "--include-all" semantics
// (i.e., no filtering and show placeholders).
type Renderer func(path string, includeAll bool) (string, error)

var renderFn Renderer

// SetRenderer allows the host application to inject a renderer implementation.
// Passing nil resets to the default internal renderer.
func SetRenderer(r Renderer) { renderFn = r }

// Opener returns the *exec.Cmd that opens the converted Markdown file for
// the user. The host application injects this so the TUI's opener honours
// the config file (opener / opener_args) without pkg/filepicker depending
// on internal/config directly.
type Opener func(path string) *exec.Cmd

var openerFn Opener

// SetOpener allows the host application to inject an opener implementation.
// Passing nil restores the built-in $EDITOR / $VISUAL fallback chain.
func SetOpener(o Opener) { openerFn = o }
