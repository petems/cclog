package anthropic

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/petems/claudger/internal/testutil"
)

// TestCreate_SendsCorrectRequest asserts the request headers and payload
// shape match Anthropic's Messages API contract.
func TestCreate_SendsCorrectRequest(t *testing.T) {
	var gotHeaders http.Header
	var gotBody CreateRequest

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeaders = r.Header.Clone()
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "msg_test",
			"model": "claude-opus-4-8",
			"content": [{"type": "text", "text": "ok"}],
			"usage": {"input_tokens": 10, "output_tokens": 3}
		}`))
	}))
	defer server.Close()

	c := New("sk-ant-test")
	c.BaseURL = server.URL

	resp, err := c.Create(CreateRequest{
		Model:     "claude-opus-4-8",
		MaxTokens: 128,
		System: []SystemBlock{{
			Type:         "text",
			Text:         "system prompt",
			CacheControl: &CacheControl{Type: "ephemeral"},
		}},
		Messages: []InputMessage{{Role: "user", Content: "hello"}},
	})
	testutil.Diff(t, false, err != nil)
	testutil.Diff(t, "ok", resp.Text())

	// Headers
	testutil.Diff(t, "sk-ant-test", gotHeaders.Get("x-api-key"))
	testutil.Diff(t, APIVersion, gotHeaders.Get("anthropic-version"))
	testutil.Diff(t, "application/json", gotHeaders.Get("content-type"))

	// Body shape
	testutil.Diff(t, "claude-opus-4-8", gotBody.Model)
	testutil.Diff(t, 128, gotBody.MaxTokens)
	if len(gotBody.System) != 1 {
		t.Fatalf("expected 1 system block, got %d", len(gotBody.System))
	}
	if gotBody.System[0].CacheControl == nil || gotBody.System[0].CacheControl.Type != "ephemeral" {
		t.Errorf("expected ephemeral cache_control on system block, got: %+v", gotBody.System[0].CacheControl)
	}
	if len(gotBody.Messages) != 1 || gotBody.Messages[0].Role != "user" {
		t.Errorf("unexpected messages payload: %+v", gotBody.Messages)
	}
}

func TestCreate_ReportsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"type":"invalid_request","message":"bad model"}}`))
	}))
	defer server.Close()

	c := New("sk-ant-test")
	c.BaseURL = server.URL

	_, err := c.Create(CreateRequest{Model: "x", Messages: []InputMessage{{Role: "user", Content: "hi"}}})
	if err == nil {
		t.Fatal("expected error on 400")
	}
	if !strings.Contains(err.Error(), "bad model") {
		t.Errorf("expected API-side message in error, got: %v", err)
	}
	// Never leak the API key in the error string.
	if strings.Contains(err.Error(), "sk-ant-test") {
		t.Errorf("API key must not appear in error: %v", err)
	}
}

func TestCreate_RequiresAPIKey(t *testing.T) {
	c := &Client{}
	_, err := c.Create(CreateRequest{Messages: []InputMessage{{Role: "user", Content: "hi"}}})
	if err == nil {
		t.Fatal("expected error with empty API key")
	}
}
