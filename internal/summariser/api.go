package summariser

import (
	"fmt"
	"strings"
	"time"

	"github.com/petems/claudger/internal/anthropic"
)

// systemPrompt is stable across invocations so it wins the prompt cache. It
// asks Claude to produce a Markdown recap suitable for weekly-review notes.
const systemPrompt = `You are helping a software engineer produce a personal recap of their day's work with Claude Code.

You will receive:
1. A local template digest of the sessions in the window (project paths, session IDs, tool counts, timings).
2. Optional partial transcripts.

Return Markdown with these top-level sections:
- ` + "`## One-line summary`" + `
- ` + "`## What I worked on`" + ` — a bulleted list, one bullet per project
- ` + "`## Loose threads`" + ` — anything that was interrupted, blocked, or is worth revisiting

Keep it terse. Prefer concrete verbs (fixed / shipped / investigated / drafted) over adjectives.
Do not fabricate details. If the input is sparse, say so.`

// APIRequest bundles everything the API summariser needs.
type APIRequest struct {
	Metas    []SessionMeta
	Since    time.Time
	Now      time.Time
	Model    string
	APIKey   string
	MaxToken int
	// BaseURL lets tests point the client at an httptest.Server.
	BaseURL string
}

// SummariseWithAPI sends the metadata digest to Anthropic's Messages API
// and returns the model's Markdown response. Prompt caching is turned on
// for the system block so repeated calls (e.g. a daily cron) hit the cache.
func SummariseWithAPI(req APIRequest) (string, error) {
	if req.APIKey == "" {
		return "", fmt.Errorf("no API key available (set ANTHROPIC_API_KEY or anthropic.api_key in config.toml)")
	}

	digest := RenderTemplate(req.Metas, req.Since, req.Now)

	client := anthropic.New(req.APIKey)
	if req.BaseURL != "" {
		client.BaseURL = req.BaseURL
	}

	model := req.Model
	if model == "" {
		model = anthropic.DefaultModel
	}
	maxTok := req.MaxToken
	if maxTok == 0 {
		maxTok = 2048
	}

	userContent := strings.TrimSpace(digest)
	if userContent == "" {
		userContent = "(no sessions in this window)"
	}

	resp, err := client.Create(anthropic.CreateRequest{
		Model:     model,
		MaxTokens: maxTok,
		System: []anthropic.SystemBlock{{
			Type:         "text",
			Text:         systemPrompt,
			CacheControl: &anthropic.CacheControl{Type: "ephemeral"},
		}},
		Messages: []anthropic.InputMessage{{
			Role:    "user",
			Content: "Local digest of the window's sessions:\n\n" + userContent,
		}},
	})
	if err != nil {
		return "", err
	}
	return resp.Text(), nil
}
