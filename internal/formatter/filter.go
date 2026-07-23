package formatter

import (
	"strings"

	"github.com/petems/claudger/internal/domain"
)

// FilterOptions controls filtering behavior for FilterMessages /
// FilterConversationLog / IsContentfulMessage. The zero value keeps the
// upstream cclog-compatible defaults.
type FilterOptions struct {
	// HideTools mirrors FormatOptions.HideTools. When true, tool_use /
	// tool_result blocks contribute no content, so messages that consist
	// only of tool calls are dropped as "empty" by the filter.
	HideTools bool
}

// IsContentfulMessage determines if a message contains meaningful content.
// Pass a FilterOptions to control whether tool_use / tool_result blocks
// contribute to the message's contentfulness.
func IsContentfulMessage(msg domain.Message, opts ...FilterOptions) bool {
	opt := FilterOptions{}
	if len(opts) > 0 {
		opt = opts[0]
	}
	// Filter out system messages
	if msg.Type == "system" {
		return false
	}

	// Filter out summary messages
	if msg.Type == "summary" {
		return false
	}

	// Filter out meta messages
	if msg.IsMeta {
		return false
	}

	// Extract content and check if it's meaningful. Use the same HideTools
	// setting the caller will render with so tool-only messages are only
	// kept when their tool blocks will actually appear in the output.
	content := ExtractMessageContentWithOptions(msg.Message, ExtractOptions{
		HideTools: opt.HideTools,
	})

	// Filter out empty messages
	if content == "" {
		return false
	}

	// Filter out API errors
	if strings.Contains(content, "API Error") {
		return false
	}

	// Filter out interrupted requests
	if strings.Contains(content, "[Request interrupted") {
		return false
	}

	// Filter out command messages
	if strings.Contains(content, "<command-name>") {
		return false
	}

	// Filter out bash inputs
	if strings.Contains(content, "<bash-input>") {
		return false
	}

	// Filter out command outputs
	if strings.Contains(content, "<local-command-stdout>") {
		return false
	}

	// Filter out system reminders and caveats
	if strings.Contains(content, "Caveat: The messages below were generated") {
		return false
	}

	return true
}

// FilterMessages filters a slice of messages based on content quality.
// Additional FilterOptions can be supplied to control tool-block handling.
func FilterMessages(messages []domain.Message, enableFiltering bool, opts ...FilterOptions) []domain.Message {
	if !enableFiltering {
		return messages
	}
	opt := FilterOptions{}
	if len(opts) > 0 {
		opt = opts[0]
	}

	var filtered []domain.Message
	for _, msg := range messages {
		if IsContentfulMessage(msg, opt) {
			filtered = append(filtered, msg)
		}
	}
	return filtered
}

// FilterConversationLog filters messages in a conversation log. Additional
// FilterOptions can be supplied to control tool-block handling.
func FilterConversationLog(log *domain.ConversationLog, enableFiltering bool, opts ...FilterOptions) *domain.ConversationLog {
	return &domain.ConversationLog{
		Messages: FilterMessages(log.Messages, enableFiltering, opts...),
		FilePath: log.FilePath,
	}
}
