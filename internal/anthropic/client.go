// Package anthropic is a hand-rolled net/http client for the small slice of
// the Anthropic Messages API claudger needs (single-shot summarisation with
// prompt caching). It intentionally avoids the official SDK to keep
// claudger's dependency tree minimal.
package anthropic

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	// DefaultBaseURL is the production Messages API endpoint.
	DefaultBaseURL = "https://api.anthropic.com"

	// APIVersion is the anthropic-version header value.
	APIVersion = "2023-06-01"

	// DefaultModel is the model claudger falls back to when neither the
	// --model flag nor the config file names one.
	DefaultModel = "claude-opus-4-8"
)

// Client is a minimal Messages API caller. Callers set APIKey; everything
// else has sensible zero-value defaults.
type Client struct {
	APIKey     string
	BaseURL    string
	HTTPClient *http.Client
}

// New returns a Client seeded with the production base URL and a 60s
// timeout. Callers may override BaseURL / HTTPClient before calling Create.
func New(apiKey string) *Client {
	return &Client{
		APIKey:     apiKey,
		BaseURL:    DefaultBaseURL,
		HTTPClient: &http.Client{Timeout: 60 * time.Second},
	}
}

// CreateRequest models a small subset of the /v1/messages request body.
type CreateRequest struct {
	Model     string         `json:"model"`
	MaxTokens int            `json:"max_tokens"`
	System    []SystemBlock  `json:"system,omitempty"`
	Messages  []InputMessage `json:"messages"`
}

// SystemBlock is a single entry in the system-prompt array. When
// CacheControl is populated the API caches this block, which fits the
// summariser's stable system prompt perfectly.
type SystemBlock struct {
	Type         string        `json:"type"`
	Text         string        `json:"text"`
	CacheControl *CacheControl `json:"cache_control,omitempty"`
}

// CacheControl marks a system block as cacheable (type: "ephemeral").
type CacheControl struct {
	Type string `json:"type"`
}

// InputMessage is a single message in the messages[] array.
type InputMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// CreateResponse models the response we need to read.
type CreateResponse struct {
	ID      string         `json:"id"`
	Model   string         `json:"model"`
	Content []ContentBlock `json:"content"`
	Usage   Usage          `json:"usage"`
	Error   *ResponseError `json:"error,omitempty"`
}

// ContentBlock is one text-shaped output block.
type ContentBlock struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// Usage exposes token counts (including cache stats) for observability.
type Usage struct {
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
}

// ResponseError is the payload of an API-side error.
type ResponseError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// Text returns the concatenated text from every text-shaped content block.
func (r *CreateResponse) Text() string {
	var out []byte
	for _, b := range r.Content {
		if b.Type == "text" {
			out = append(out, []byte(b.Text)...)
		}
	}
	return string(out)
}

// Create sends a Messages request and returns the parsed response. Errors
// intentionally do not include the API key or full response body; they
// include the HTTP status code and the API-side error message when present
// so the caller can surface something actionable.
func (c *Client) Create(req CreateRequest) (*CreateResponse, error) {
	if c.APIKey == "" {
		return nil, fmt.Errorf("anthropic: API key is empty (set ANTHROPIC_API_KEY or anthropic.api_key in config.toml)")
	}
	if req.Model == "" {
		req.Model = DefaultModel
	}
	if req.MaxTokens == 0 {
		req.MaxTokens = 2048
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}

	base := c.BaseURL
	if base == "" {
		base = DefaultBaseURL
	}
	httpReq, err := http.NewRequest(http.MethodPost, base+"/v1/messages", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	httpReq.Header.Set("content-type", "application/json")
	httpReq.Header.Set("x-api-key", c.APIKey)
	httpReq.Header.Set("anthropic-version", APIVersion)

	httpClient := c.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	resp, err := httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	rawBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var parsed CreateResponse
	if err := json.Unmarshal(rawBody, &parsed); err != nil {
		return nil, fmt.Errorf("parse response (status %d): %w", resp.StatusCode, err)
	}

	if resp.StatusCode >= 400 || parsed.Error != nil {
		msg := "unknown"
		if parsed.Error != nil {
			msg = parsed.Error.Message
		}
		return &parsed, fmt.Errorf("anthropic api error (status %d): %s", resp.StatusCode, msg)
	}

	return &parsed, nil
}
