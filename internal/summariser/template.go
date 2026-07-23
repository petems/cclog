package summariser

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// RenderTemplate emits a compact Markdown digest from a slice of
// SessionMeta. Zero API calls; useful as a fast local recap or as the input
// to an API-based summariser. Sessions are ordered by StartedAt.
func RenderTemplate(metas []SessionMeta, since time.Time, now time.Time) string {
	sorted := make([]SessionMeta, len(metas))
	copy(sorted, metas)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].StartedAt.Before(sorted[j].StartedAt)
	})

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Summary — %s\n\n", now.Format("2006-01-02")))
	sb.WriteString(fmt.Sprintf("**Window:** since %s • **Sessions:** %d\n\n",
		since.Format(time.RFC3339), len(sorted)))

	if len(sorted) == 0 {
		sb.WriteString("_No sessions in this window._\n")
		return sb.String()
	}

	for _, m := range sorted {
		title := m.Title
		if title == "" {
			title = "(untitled)"
		}
		sb.WriteString(fmt.Sprintf("## %s\n\n", title))
		sb.WriteString(fmt.Sprintf("- **Project:** `%s`\n", m.Project))
		sb.WriteString(fmt.Sprintf("- **Session:** `%s`\n", m.SessionID))
		sb.WriteString(fmt.Sprintf("- **Span:** %s – %s\n",
			m.StartedAt.Format("2006-01-02 15:04"),
			m.EndedAt.Format("15:04")))
		sb.WriteString(fmt.Sprintf("- **Messages:** %d\n", m.MsgCount))
		if len(m.Tools) > 0 {
			sb.WriteString(fmt.Sprintf("- **Tools:** %s\n", strings.Join(m.Tools, ", ")))
		}
		sb.WriteString("\n")
	}

	return sb.String()
}
