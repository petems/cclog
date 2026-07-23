package formatter

import (
	"strings"
	"testing"
	"time"

	"github.com/petems/claudger/internal/domain"
	"github.com/petems/claudger/internal/testutil"
)

func TestFormatConversationToMarkdownWithoutUUID(t *testing.T) {
	// Test default behavior (no UUID)
	timestamp1, _ := time.Parse(time.RFC3339, "2025-07-06T05:01:29.618Z")

	log := &domain.ConversationLog{
		FilePath: "/test/path/sample.jsonl",
		Messages: []domain.Message{
			{
				Type:      "user",
				UUID:      "user-uuid-1",
				Timestamp: timestamp1,
				Message: map[string]interface{}{
					"role":    "user",
					"content": "Hello, how are you?",
				},
			},
		},
	}

	markdown := FormatConversationToMarkdown(log)

	// Check that UUID is NOT included by default
	if strings.Contains(markdown, "UUID:") {
		t.Error("Markdown should not contain UUID by default")
	}

	if !strings.Contains(markdown, "Hello, how are you?") {
		t.Error("Markdown should contain user message content")
	}
}

func TestFormatConversationToMarkdownWithUUID(t *testing.T) {
	// Test with UUID enabled
	timestamp1, _ := time.Parse(time.RFC3339, "2025-07-06T05:01:29.618Z")

	log := &domain.ConversationLog{
		FilePath: "/test/path/sample.jsonl",
		Messages: []domain.Message{
			{
				Type:      "user",
				UUID:      "user-uuid-1",
				Timestamp: timestamp1,
				Message: map[string]interface{}{
					"role":    "user",
					"content": "Hello, how are you?",
				},
			},
		},
	}

	markdown := FormatConversationToMarkdown(log, FormatOptions{ShowUUID: true})

	// Check that UUID IS included when enabled
	if !strings.Contains(markdown, "UUID: user-uuid-1") {
		t.Error("Markdown should contain UUID when enabled")
	}
}

func TestFormatConversationToMarkdown(t *testing.T) {
	// Create test data
	timestamp1, _ := time.Parse(time.RFC3339, "2025-07-06T05:01:29.618Z")
	timestamp2, _ := time.Parse(time.RFC3339, "2025-07-06T05:01:44.663Z")

	log := &domain.ConversationLog{
		FilePath: "/test/path/sample.jsonl",
		Messages: []domain.Message{
			{
				Type:      "user",
				UUID:      "user-uuid-1",
				Timestamp: timestamp1,
				Message: map[string]interface{}{
					"role":    "user",
					"content": "Hello, how are you?",
				},
			},
			{
				Type:      "assistant",
				UUID:      "assistant-uuid-1",
				Timestamp: timestamp2,
				Message: map[string]interface{}{
					"role": "assistant",
					"content": []interface{}{
						map[string]interface{}{
							"type": "text",
							"text": "I'm doing well, thank you!",
						},
					},
				},
			},
		},
	}

	markdown := FormatConversationToMarkdown(log)

	// Check if markdown contains expected elements
	if !strings.Contains(markdown, "# Conversation Log") {
		t.Error("Markdown should contain main title")
	}

	if !strings.Contains(markdown, "**File:** `/test/path/sample.jsonl`") {
		t.Error("Markdown should contain file path")
	}

	if !strings.Contains(markdown, "## User") {
		t.Error("Markdown should contain user section")
	}

	if !strings.Contains(markdown, "## Assistant") {
		t.Error("Markdown should contain assistant section")
	}

	if !strings.Contains(markdown, "Hello, how are you?") {
		t.Error("Markdown should contain user message content")
	}

	if !strings.Contains(markdown, "I'm doing well, thank you!") {
		t.Error("Markdown should contain assistant message content")
	}

	// Check that timestamp is formatted correctly (depends on system timezone)
	if !strings.Contains(markdown, "2025-07-06") {
		t.Error("Markdown should contain formatted date")
	}

	// Check that timestamp format is correct (HH:MM:SS format)
	if !strings.Contains(markdown, "**Time:**") {
		t.Error("Markdown should contain timestamp label")
	}
}

func TestFormatMultipleConversationsToMarkdown(t *testing.T) {
	timestamp1, _ := time.Parse(time.RFC3339, "2025-07-06T05:01:29.618Z")

	logs := []*domain.ConversationLog{
		{
			FilePath: "/test/log1.jsonl",
			Messages: []domain.Message{
				{
					Type:      "user",
					UUID:      "user-uuid-1",
					Timestamp: timestamp1,
					Message: map[string]interface{}{
						"role":    "user",
						"content": "First conversation",
					},
				},
			},
		},
		{
			FilePath: "/test/log2.jsonl",
			Messages: []domain.Message{
				{
					Type:      "user",
					UUID:      "user-uuid-2",
					Timestamp: timestamp1,
					Message: map[string]interface{}{
						"role":    "user",
						"content": "Second conversation",
					},
				},
			},
		},
	}

	markdown := FormatMultipleConversationsToMarkdown(logs)

	if !strings.Contains(markdown, "# Claude Conversation Logs") {
		t.Error("Markdown should contain main title for multiple conversations")
	}

	if !strings.Contains(markdown, "First conversation") {
		t.Error("Markdown should contain first conversation content")
	}

	if !strings.Contains(markdown, "Second conversation") {
		t.Error("Markdown should contain second conversation content")
	}

	if !strings.Contains(markdown, "log1.jsonl") {
		t.Error("Markdown should contain first log filename")
	}

	if !strings.Contains(markdown, "log2.jsonl") {
		t.Error("Markdown should contain second log filename")
	}
}

func TestExtractMessageContent(t *testing.T) {
	tests := []struct {
		name     string
		message  interface{}
		expected string
	}{
		{
			name: "simple string content",
			message: map[string]interface{}{
				"role":    "user",
				"content": "Hello world",
			},
			expected: "Hello world",
		},
		{
			name: "complex content array",
			message: map[string]interface{}{
				"role": "assistant",
				"content": []interface{}{
					map[string]interface{}{
						"type": "text",
						"text": "Response text",
					},
				},
			},
			expected: "Response text",
		},
		{
			name:     "nil message",
			message:  nil,
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ExtractMessageContent(tt.message)
			testutil.Diff(t, tt.expected, result)
		})
	}
}

func TestExtractMessageContentWithPlaceholders(t *testing.T) {
	tests := []struct {
		name             string
		message          interface{}
		showPlaceholders bool
		expectedWithout  string
		expectedWith     string
	}{
		{
			name: "meta message with isMeta flag",
			message: map[string]interface{}{
				"role":    "user",
				"content": "Caveat: The messages below were generated by the user while running local commands.",
			},
			showPlaceholders: true,
			expectedWithout:  "Caveat: The messages below were generated by the user while running local commands.",
			expectedWith:     "*[System warning message - contains caveats about local commands]*",
		},
		{
			name: "command execution message",
			message: map[string]interface{}{
				"role":    "user",
				"content": "<command-name>/ide</command-name>\n<command-message>ide</command-message>\n<command-args></command-args>",
			},
			showPlaceholders: true,
			expectedWithout:  "<command-name>/ide</command-name>\n<command-message>ide</command-message>\n<command-args></command-args>",
			expectedWith:     "*[Command executed: /ide]*",
		},
		{
			name: "command output message",
			message: map[string]interface{}{
				"role":    "user",
				"content": "<local-command-stdout>Connected to Visual Studio Code.</local-command-stdout>",
			},
			showPlaceholders: true,
			expectedWithout:  "<local-command-stdout>Connected to Visual Studio Code.</local-command-stdout>",
			expectedWith:     "*[Command output: Connected to Visual Studio Code.]*",
		},
		{
			name: "empty content",
			message: map[string]interface{}{
				"role":    "assistant",
				"content": "",
			},
			showPlaceholders: true,
			expectedWithout:  "",
			expectedWith:     "*[Empty message content]*",
		},
		{
			name: "empty content with tool use result",
			message: map[string]interface{}{
				"role":    "user",
				"content": "",
				"toolUseResult": map[string]interface{}{
					"type":     "create",
					"filePath": "/tmp/test.txt",
					"content":  "",
				},
			},
			showPlaceholders: true,
			expectedWithout:  "",
			expectedWith:     "*[File created: /tmp/test.txt (empty)]*",
		},
		{
			name: "empty content with command result",
			message: map[string]interface{}{
				"role":    "user",
				"content": "",
				"toolUseResult": map[string]interface{}{
					"stdout":      "",
					"stderr":      "",
					"interrupted": false,
				},
			},
			showPlaceholders: true,
			expectedWithout:  "",
			expectedWith:     "*[Command executed successfully (no output)]*",
		},
		{
			name: "normal message unchanged",
			message: map[string]interface{}{
				"role":    "user",
				"content": "This is a normal user message",
			},
			showPlaceholders: true,
			expectedWithout:  "This is a normal user message",
			expectedWith:     "This is a normal user message",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Original behavior tests still expect HideTools default. Since
			// the new default renders tools inline, force HideTools:true so
			// these fixtures — which cover placeholder rendering paths —
			// keep their historical semantics.
			result := ExtractMessageContentWithOptions(tt.message, ExtractOptions{HideTools: true})
			testutil.Diff(t, tt.expectedWithout, result)

			result = ExtractMessageContentWithOptions(tt.message, ExtractOptions{
				ShowPlaceholders: tt.showPlaceholders,
				HideTools:        true,
			})
			testutil.Diff(t, tt.expectedWith, result)
		})
	}
}

// TestExtractMessageContent_ToolUseRendered ensures tool_use blocks emit
// fenced code (bash special-case for Bash, JSON fallback otherwise) when
// HideTools is false.
func TestExtractMessageContent_ToolUseRendered(t *testing.T) {
	bashMsg := map[string]interface{}{
		"role": "assistant",
		"content": []interface{}{
			map[string]interface{}{
				"type": "tool_use",
				"id":   "toolu_bash",
				"name": "Bash",
				"input": map[string]interface{}{
					"command":     "ls -la",
					"description": "list dir",
				},
			},
		},
	}
	got := ExtractMessageContentWithOptions(bashMsg, ExtractOptions{})
	if !strings.Contains(got, "**🛠️ Bash**") {
		t.Errorf("expected Bash header, got: %q", got)
	}
	if !strings.Contains(got, "list dir") {
		t.Errorf("expected description in Bash header, got: %q", got)
	}
	if !strings.Contains(got, "```bash\nls -la\n```") {
		t.Errorf("expected bash-fenced command, got: %q", got)
	}

	// Non-Bash tool: JSON fence.
	lsMsg := map[string]interface{}{
		"role": "assistant",
		"content": []interface{}{
			map[string]interface{}{
				"type":  "tool_use",
				"id":    "toolu_ls",
				"name":  "LS",
				"input": map[string]interface{}{"path": "/tmp"},
			},
		},
	}
	got = ExtractMessageContentWithOptions(lsMsg, ExtractOptions{})
	if !strings.Contains(got, "**🛠️ LS**") {
		t.Errorf("expected LS header, got: %q", got)
	}
	if !strings.Contains(got, "```json") {
		t.Errorf("expected json fence, got: %q", got)
	}
	if !strings.Contains(got, "\"path\": \"/tmp\"") {
		t.Errorf("expected input path in JSON, got: %q", got)
	}

	// HideTools=true suppresses the block entirely.
	got = ExtractMessageContentWithOptions(lsMsg, ExtractOptions{HideTools: true})
	if got != "" {
		t.Errorf("HideTools should suppress tool_use, got: %q", got)
	}
}

// TestExtractMessageContent_ToolResultRendered ensures tool_result blocks
// render both string and array-form content and switch to an error header
// when is_error is true.
func TestExtractMessageContent_ToolResultRendered(t *testing.T) {
	strMsg := map[string]interface{}{
		"role": "user",
		"content": []interface{}{
			map[string]interface{}{
				"type":        "tool_result",
				"tool_use_id": "toolu_bash",
				"content":     "hello from stdout",
			},
		},
	}
	got := ExtractMessageContentWithOptions(strMsg, ExtractOptions{})
	if !strings.Contains(got, "**↳ Result**") {
		t.Errorf("expected result header, got: %q", got)
	}
	if !strings.Contains(got, "hello from stdout") {
		t.Errorf("expected result body, got: %q", got)
	}

	// Array-form content (Claude's frequent form) with is_error → Error header.
	errMsg := map[string]interface{}{
		"role": "user",
		"content": []interface{}{
			map[string]interface{}{
				"type":        "tool_result",
				"tool_use_id": "toolu_ls",
				"is_error":    true,
				"content": []interface{}{
					map[string]interface{}{"type": "text", "text": "permission denied"},
				},
			},
		},
	}
	got = ExtractMessageContentWithOptions(errMsg, ExtractOptions{})
	if !strings.Contains(got, "**↳ Error**") {
		t.Errorf("expected error header on is_error, got: %q", got)
	}
	if !strings.Contains(got, "permission denied") {
		t.Errorf("expected error body, got: %q", got)
	}
}

// TestFormatConversationToMarkdown_HideToolsFlag verifies the option
// propagates from FormatOptions.HideTools through to the rendered document.
func TestFormatConversationToMarkdown_HideToolsFlag(t *testing.T) {
	ts, _ := time.Parse(time.RFC3339, "2025-07-06T05:01:29.618Z")
	log := &domain.ConversationLog{
		FilePath: "/tmp/t.jsonl",
		Messages: []domain.Message{{
			Type:      "assistant",
			UUID:      "u1",
			Timestamp: ts,
			Message: map[string]interface{}{
				"role": "assistant",
				"content": []interface{}{
					map[string]interface{}{
						"type": "tool_use", "name": "Bash",
						"input": map[string]interface{}{"command": "echo hi"},
					},
				},
			},
		}},
	}

	// Default: HideTools=false → tool block rendered.
	md := FormatConversationToMarkdown(log)
	if !strings.Contains(md, "echo hi") {
		t.Errorf("default should render Bash command, got: %q", md)
	}

	// HideTools=true → tool block suppressed.
	md = FormatConversationToMarkdown(log, FormatOptions{HideTools: true})
	if strings.Contains(md, "echo hi") {
		t.Errorf("HideTools=true should suppress tool block, got: %q", md)
	}
}
