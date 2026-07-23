package formatter

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/petems/claudger/internal/domain"
)

// FormatOptions controls how messages are formatted
type FormatOptions struct {
	ShowUUID         bool
	ShowPlaceholders bool
	// HideTools suppresses inline rendering of tool_use / tool_result blocks.
	// When false (default) the Markdown output includes fenced blocks for tool
	// calls and their results; when true the output reverts to the upstream
	// behavior of only surfacing tools via placeholders (or omitting them).
	HideTools bool
}

// ExtractOptions controls how ExtractMessageContent turns Claude's nested
// message payload into a string. It is the underlying options struct behind
// the varargs-style ExtractMessageContent shim.
type ExtractOptions struct {
	ShowPlaceholders bool
	// HideTools mirrors FormatOptions.HideTools — when false, tool_use and
	// tool_result blocks are rendered inline as fenced code.
	HideTools bool
}

// resolveOptions applies defaults when options are omitted
func resolveOptions(options ...FormatOptions) FormatOptions {
	opt := FormatOptions{ShowUUID: false}
	if len(options) > 0 {
		opt = options[0]
	}
	return opt
}

// sortedMessages returns a new slice of messages sorted by timestamp asc
func sortedMessages(msgs []domain.Message) []domain.Message {
	messages := make([]domain.Message, len(msgs))
	copy(messages, msgs)
	sort.Slice(messages, func(i, j int) bool {
		return messages[i].Timestamp.Before(messages[j].Timestamp)
	})
	return messages
}

// FormatConversationToMarkdown converts a single conversation log to markdown with optional FormatOptions
func FormatConversationToMarkdown(log *domain.ConversationLog, options ...FormatOptions) string {
	opt := resolveOptions(options...)
	var sb strings.Builder

	// Header
	sb.WriteString("# Conversation Log\n\n")
	sb.WriteString(fmt.Sprintf("**File:** `%s`\n", log.FilePath))
	sb.WriteString(fmt.Sprintf("**Messages:** %d\n\n", len(log.Messages)))

	// Sort messages by timestamp for chronological order
	messages := sortedMessages(log.Messages)

	// Process messages
	for _, msg := range messages {
		if msg.Type == "summary" {
			continue // Skip summary messages for now
		}

		sb.WriteString(formatMessage(msg, opt))
		sb.WriteString("\n")
	}

	return sb.String()
}

// FormatMultipleConversationsToMarkdown converts multiple conversation logs to markdown with optional FormatOptions
func FormatMultipleConversationsToMarkdown(logs []*domain.ConversationLog, options ...FormatOptions) string {
	opt := resolveOptions(options...)
	var sb strings.Builder

	// Main header
	sb.WriteString("# Claude Conversation Logs\n\n")
	sb.WriteString(fmt.Sprintf("**Total Conversations:** %d\n\n", len(logs)))

	// Table of contents
	sb.WriteString("## Table of Contents\n\n")
	for i, log := range logs {
		filename := filepath.Base(log.FilePath)
		sb.WriteString(fmt.Sprintf("%d. [%s](#%s)\n", i+1, filename, makeAnchorFromFilename(filename)))
	}
	sb.WriteString("\n")

	// Individual conversations
	for _, log := range logs {
		filename := filepath.Base(log.FilePath)
		sb.WriteString(fmt.Sprintf("## %s\n\n", filename))

		// Sort messages by timestamp
		messages := sortedMessages(log.Messages)

		for _, msg := range messages {
			if msg.Type == "summary" {
				continue
			}
			sb.WriteString(formatMessage(msg, opt))
			sb.WriteString("\n")
		}

		sb.WriteString("---\n\n")
	}

	return sb.String()
}

// makeAnchorFromFilename creates a simple markdown anchor from a filename
func makeAnchorFromFilename(name string) string {
	return strings.ToLower(strings.ReplaceAll(name, ".", ""))
}

// formatMessage formats a single message to markdown with optional FormatOptions
func formatMessage(msg domain.Message, options ...FormatOptions) string {
	opt := FormatOptions{ShowUUID: false}
	if len(options) > 0 {
		opt = options[0]
	}
	var sb strings.Builder

	// Determine message type and format accordingly
	switch msg.Type {
	case "user":
		sb.WriteString("## User\n\n")
	case "assistant":
		sb.WriteString("## Assistant\n\n")
	default:
		// Fallback title casing: capitalize first letter
		t := msg.Type
		if t != "" {
			t = strings.ToUpper(t[:1]) + t[1:]
		}
		sb.WriteString(fmt.Sprintf("## %s\n\n", t))
	}

	// Add timestamp using system timezone
	localTime := msg.Timestamp.In(GetSystemTimezone())
	sb.WriteString(fmt.Sprintf("**Time:** %s\n\n", localTime.Format("2006-01-02 15:04:05")))

	// Extract and format message content
	content := ExtractMessageContentWithOptions(msg.Message, ExtractOptions{
		ShowPlaceholders: opt.ShowPlaceholders,
		HideTools:        opt.HideTools,
	})
	if content != "" {
		sb.WriteString(content)
		sb.WriteString("\n\n")
	}

	// Add metadata if present and enabled
	if opt.ShowUUID && msg.UUID != "" {
		sb.WriteString(fmt.Sprintf("*UUID: %s*\n\n", msg.UUID))
	}

	return sb.String()
}

// ExtractMessageContent extracts readable content from the message field with
// optional informative placeholders. Tool_use / tool_result blocks are
// rendered inline by default. Pass ExtractMessageContentWithOptions with
// HideTools: true to suppress them.
func ExtractMessageContent(message interface{}, showPlaceholders ...bool) string {
	opts := ExtractOptions{}
	if len(showPlaceholders) > 0 {
		opts.ShowPlaceholders = showPlaceholders[0]
	}
	return ExtractMessageContentWithOptions(message, opts)
}

// ExtractMessageContentWithOptions is the underlying content extractor. When
// opts.HideTools is false (the default), tool_use and tool_result blocks in
// Claude's array-form content are emitted as fenced code blocks alongside any
// text parts. When opts.HideTools is true, tool blocks contribute nothing to
// the returned string and the caller (placeholder mode) can still surface
// them via placeholders.
func ExtractMessageContentWithOptions(message interface{}, opts ExtractOptions) string {
	if message == nil {
		return ""
	}

	msgMap, ok := message.(map[string]interface{})
	if !ok {
		return fmt.Sprintf("%v", message)
	}

	content, exists := msgMap["content"]
	if !exists {
		return ""
	}

	// Handle string content
	if str, ok := content.(string); ok {
		if opts.ShowPlaceholders {
			return generatePlaceholderForContent(str, msgMap)
		}
		return str
	}

	// Handle array content (Claude's complex message format)
	if contentArray, ok := content.([]interface{}); ok {
		var parts []string
		var hasToolUse bool
		var hasToolResult bool
		var toolNames []string
		var toolOperations []string

		for _, item := range contentArray {
			itemMap, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			itemType, exists := itemMap["type"]
			if !exists {
				continue
			}
			switch itemType {
			case "text":
				if text, exists := itemMap["text"]; exists {
					if textStr, ok := text.(string); ok {
						parts = append(parts, textStr)
					}
				}
			case "tool_use":
				hasToolUse = true
				if toolName, exists := itemMap["name"]; exists {
					if toolNameStr, ok := toolName.(string); ok {
						toolNames = append(toolNames, toolNameStr)
					}
				}
				if !opts.HideTools {
					if rendered := renderToolUseBlock(itemMap); rendered != "" {
						parts = append(parts, rendered)
					}
				}
			case "tool_result":
				hasToolResult = true
				if toolUseID, exists := itemMap["tool_use_id"]; exists {
					if toolID, ok := toolUseID.(string); ok {
						toolOperations = append(toolOperations, toolID)
					}
				}
				if !opts.HideTools {
					if rendered := renderToolResultBlock(itemMap); rendered != "" {
						parts = append(parts, rendered)
					}
				}
			}
		}

		result := strings.Join(parts, "\n\n")
		if opts.ShowPlaceholders {
			if result == "" && (hasToolUse || hasToolResult) {
				return generatePlaceholderForToolOperation(msgMap, hasToolUse, hasToolResult, toolNames, toolOperations)
			}
			return generatePlaceholderForContent(result, msgMap)
		}
		return result
	}

	return fmt.Sprintf("%v", content)
}

// renderToolUseBlock formats a single tool_use content item as Markdown.
// Bash calls get a `bash`-fenced command block (highest-value case for humans
// reading the log); every other tool gets a `json`-fenced pretty-printed
// input block.
func renderToolUseBlock(item map[string]interface{}) string {
	name, _ := item["name"].(string)
	if name == "" {
		name = "tool"
	}

	// Bash special-case: unwrap input.command into a bash fence.
	if name == "Bash" {
		if input, ok := item["input"].(map[string]interface{}); ok {
			if cmd, ok := input["command"].(string); ok && cmd != "" {
				desc, _ := input["description"].(string)
				var sb strings.Builder
				sb.WriteString(fmt.Sprintf("**🛠️ %s**", name))
				if desc != "" {
					sb.WriteString(fmt.Sprintf(" — %s", desc))
				}
				sb.WriteString("\n\n```bash\n")
				sb.WriteString(cmd)
				if !strings.HasSuffix(cmd, "\n") {
					sb.WriteString("\n")
				}
				sb.WriteString("```")
				return sb.String()
			}
		}
	}

	// Default: pretty-printed JSON of input.
	inputJSON := "{}"
	if input, exists := item["input"]; exists {
		if b, err := json.MarshalIndent(input, "", "  "); err == nil {
			inputJSON = string(b)
		}
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("**🛠️ %s**\n\n```json\n", name))
	sb.WriteString(inputJSON)
	sb.WriteString("\n```")
	return sb.String()
}

// renderToolResultBlock formats a single tool_result content item as
// Markdown. Content can be a plain string or an array of {type:"text",text}
// blocks; is_error flips the header.
func renderToolResultBlock(item map[string]interface{}) string {
	header := "**↳ Result**"
	if isErr, ok := item["is_error"].(bool); ok && isErr {
		header = "**↳ Error**"
	}

	body := ""
	switch content := item["content"].(type) {
	case string:
		body = content
	case []interface{}:
		var texts []string
		for _, c := range content {
			cm, ok := c.(map[string]interface{})
			if !ok {
				continue
			}
			if t, _ := cm["type"].(string); t == "text" {
				if s, ok := cm["text"].(string); ok {
					texts = append(texts, s)
				}
			}
		}
		body = strings.Join(texts, "\n")
	}
	if body == "" {
		return fmt.Sprintf("%s *(no output)*", header)
	}

	var sb strings.Builder
	sb.WriteString(header)
	sb.WriteString("\n\n```\n")
	sb.WriteString(body)
	if !strings.HasSuffix(body, "\n") {
		sb.WriteString("\n")
	}
	sb.WriteString("```")
	return sb.String()
}

// generatePlaceholderForContent generates informative placeholders for filtered content
func generatePlaceholderForContent(content string, msgMap map[string]interface{}) string {
	if content == "" {
		// Check for tool use result metadata for empty content
		if toolUseResult, exists := msgMap["toolUseResult"]; exists {
			if turMap, ok := toolUseResult.(map[string]interface{}); ok {
				return generatePlaceholderForToolUseResult(turMap)
			}
		}
		return "*[Empty message content]*"
	}

	// Check for system warning messages
	if strings.HasPrefix(content, "Caveat:") {
		return "*[System warning message - contains caveats about local commands]*"
	}

	// Check for command execution
	if strings.Contains(content, "<command-name>") && strings.Contains(content, "</command-name>") {
		// Extract command name
		start := strings.Index(content, "<command-name>") + len("<command-name>")
		end := strings.Index(content, "</command-name>")
		if start < end {
			commandName := content[start:end]
			return fmt.Sprintf("*[Command executed: %s]*", commandName)
		}
		return "*[Command executed]*"
	}

	// Check for command output
	if strings.Contains(content, "<local-command-stdout>") && strings.Contains(content, "</local-command-stdout>") {
		// Extract output content
		start := strings.Index(content, "<local-command-stdout>") + len("<local-command-stdout>")
		end := strings.Index(content, "</local-command-stdout>")
		if start < end {
			output := content[start:end]
			return fmt.Sprintf("*[Command output: %s]*", output)
		}
		return "*[Command output]*"
	}

	// Return original content for normal messages
	return content
}

// generatePlaceholderForToolOperation generates placeholders for tool use/result operations with empty content
func generatePlaceholderForToolOperation(msgMap map[string]interface{}, hasToolUse, hasToolResult bool, toolNames, toolOperations []string) string {
	if hasToolUse && len(toolNames) > 0 {
		if len(toolNames) == 1 {
			return fmt.Sprintf("*[Tool used: %s (no output)]*", toolNames[0])
		}
		return fmt.Sprintf("*[Tools used: %s (no output)]*", strings.Join(toolNames, ", "))
	}

	if hasToolResult {
		// Check for tool use result metadata
		if toolUseResult, exists := msgMap["toolUseResult"]; exists {
			if turMap, ok := toolUseResult.(map[string]interface{}); ok {
				return generatePlaceholderForToolUseResult(turMap)
			}
		}
		return "*[Tool operation completed (no output)]*"
	}

	return "*[Empty message content]*"
}

// generatePlaceholderForToolUseResult generates specific placeholders based on tool use result metadata
func generatePlaceholderForToolUseResult(turMap map[string]interface{}) string {
	// Check for file operations
	if opType, exists := turMap["type"]; exists {
		if typeStr, ok := opType.(string); ok {
			switch typeStr {
			case "create":
				if filePath, exists := turMap["filePath"]; exists {
					if pathStr, ok := filePath.(string); ok {
						return fmt.Sprintf("*[File created: %s (empty)]*", pathStr)
					}
				}
				return "*[File created (empty)]*"
			case "modify":
				if filePath, exists := turMap["filePath"]; exists {
					if pathStr, ok := filePath.(string); ok {
						return fmt.Sprintf("*[File modified: %s (no output)]*", pathStr)
					}
				}
				return "*[File modified (no output)]*"
			case "delete":
				if filePath, exists := turMap["filePath"]; exists {
					if pathStr, ok := filePath.(string); ok {
						return fmt.Sprintf("*[File deleted: %s]*", pathStr)
					}
				}
				return "*[File deleted]*"
			}
		}
	}

	// Check for command execution results
	if stdout, hasStdout := turMap["stdout"]; hasStdout {
		if stderr, hasStderr := turMap["stderr"]; hasStderr {
			if stdoutStr, ok := stdout.(string); ok {
				if stderrStr, ok := stderr.(string); ok {
					if stdoutStr == "" && stderrStr == "" {
						return "*[Command executed successfully (no output)]*"
					}
				}
			}
		}
	}

	// Check for interrupted status
	if interrupted, exists := turMap["interrupted"]; exists {
		if interruptedBool, ok := interrupted.(bool); ok && interruptedBool {
			return "*[Tool operation interrupted]*"
		}
	}

	return "*[Tool operation completed (no output)]*"
}
