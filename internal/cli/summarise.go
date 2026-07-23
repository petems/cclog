package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/petems/claudger/internal/config"
	"github.com/petems/claudger/internal/summariser"
)

// RunSummarise executes the `claudger summarise` verb. It resolves --since
// and --project against the config file, walks the target directory,
// renders either a local template digest or an Anthropic-API summary, and
// writes the result to stdout or --output.
func RunSummarise(c Config, cfg *config.Config) (string, error) {
	if cfg == nil {
		cfg = &config.Config{}
	}

	sinceSpec := firstNonEmpty(c.SummariseSince, cfg.Summarise.DefaultSince, "today")
	now := time.Now()
	since, err := summariser.ParseSince(sinceSpec, now)
	if err != nil {
		return "", err
	}

	projectSpec := firstNonEmpty(c.SummariseProj, cfg.Summarise.DefaultProject, "cwd")
	root, err := resolveProjectRoot(projectSpec)
	if err != nil {
		return "", err
	}

	metas, err := summariser.Discover(root, since)
	if err != nil {
		return "", err
	}

	var out string
	if c.SummariseAPI {
		apiKey := firstNonEmpty(os.Getenv("ANTHROPIC_API_KEY"), cfg.Anthropic.APIKey)
		model := firstNonEmpty(c.SummariseModel, cfg.Anthropic.Model)
		out, err = summariser.SummariseWithAPI(summariser.APIRequest{
			Metas:  metas,
			Since:  since,
			Now:    now,
			Model:  model,
			APIKey: apiKey,
		})
		if err != nil {
			return "", err
		}
	} else {
		out = summariser.RenderTemplate(metas, since, now)
	}

	if c.OutputPath != "" {
		outputDir := filepath.Dir(c.OutputPath)
		if outputDir != "." {
			if err := os.MkdirAll(outputDir, 0755); err != nil {
				return "", fmt.Errorf("create output dir: %w", err)
			}
		}
		if err := os.WriteFile(c.OutputPath, []byte(out), 0644); err != nil {
			return "", fmt.Errorf("write output: %w", err)
		}
	}
	return out, nil
}

// resolveProjectRoot maps a --project spec to a filesystem path.
//   - "cwd" (default): the encoded ~/.claude/projects/<encoded-cwd> directory.
//   - "global": the global ~/.claude/projects directory.
//   - anything else: treated as an absolute filesystem path.
func resolveProjectRoot(spec string) (string, error) {
	spec = strings.TrimSpace(spec)
	switch strings.ToLower(spec) {
	case "", "cwd":
		if dir, ok := encodedProjectDir(); ok {
			return dir, nil
		}
		return "", fmt.Errorf("could not resolve CWD project dir")
	case "global":
		return getGlobalProjectsDir(), nil
	default:
		if !filepath.IsAbs(spec) {
			return "", fmt.Errorf("--project must be cwd, global, or an absolute path (got %q)", spec)
		}
		return spec, nil
	}
}

func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if v != "" {
			return v
		}
	}
	return ""
}
