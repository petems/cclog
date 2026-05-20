// Package redact wraps gitleaks' detector to strip secrets from rendered
// conversation content before it is written to disk, stdout, or the TUI preview.
package redact

import (
	"fmt"
	"strings"
	"sync"

	"github.com/spf13/viper"
	"github.com/zricethezav/gitleaks/v8/config"
	"github.com/zricethezav/gitleaks/v8/detect"
)

// Redactor replaces detected secrets with `[REDACTED:<rule-id>]` placeholders.
type Redactor struct {
	detector *detect.Detector
}

var (
	defaultOnce sync.Once
	defaultRed  *Redactor
	defaultErr  error
)

// Default returns a process-wide Redactor backed by gitleaks' default ruleset.
// The detector is built lazily on first use and cached.
func Default() (*Redactor, error) {
	defaultOnce.Do(func() {
		defaultRed, defaultErr = New()
	})
	return defaultRed, defaultErr
}

// New builds a Redactor from gitleaks' embedded default config.
func New() (*Redactor, error) {
	v := viper.New()
	v.SetConfigType("toml")
	if err := v.ReadConfig(strings.NewReader(config.DefaultConfig)); err != nil {
		return nil, fmt.Errorf("redact: read default config: %w", err)
	}
	var vc config.ViperConfig
	if err := v.Unmarshal(&vc); err != nil {
		return nil, fmt.Errorf("redact: unmarshal default config: %w", err)
	}
	cfg, err := vc.Translate()
	if err != nil {
		return nil, fmt.Errorf("redact: translate default config: %w", err)
	}
	return &Redactor{detector: detect.NewDetector(cfg)}, nil
}

// RedactString returns s with every gitleaks finding replaced by
// `[REDACTED:<rule-id>]`. Non-secret text is returned unchanged.
func (r *Redactor) RedactString(s string) string {
	if r == nil || r.detector == nil || s == "" {
		return s
	}
	findings := r.detector.DetectString(s)
	if len(findings) == 0 {
		return s
	}
	out := s
	for _, f := range findings {
		if f.Match == "" {
			continue
		}
		out = strings.ReplaceAll(out, f.Match, fmt.Sprintf("[REDACTED:%s]", f.RuleID))
	}
	return out
}
