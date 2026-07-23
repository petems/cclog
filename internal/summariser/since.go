// Package summariser rolls up Claude Code sessions from a time window into a
// digest — either a local template render or an Anthropic-API-generated
// summary. Session discovery, --since parsing, and template rendering live
// here; the API client lives under internal/anthropic.
package summariser

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// ParseSince converts a --since spec to an absolute cutoff time. Supported
// forms:
//   - "today" (or empty)   → local-tz midnight
//   - Go duration strings  → time.Now().Add(-d), extended with d/w suffixes
//     (e.g. "1d", "3h", "2w")
//   - RFC3339 timestamps   → parsed as-is
//
// The returned time is the exclusive lower bound: sessions with mtime >=
// cutoff are considered in-window.
func ParseSince(spec string, now time.Time) (time.Time, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" || strings.EqualFold(spec, "today") {
		y, m, d := now.Date()
		return time.Date(y, m, d, 0, 0, 0, 0, now.Location()), nil
	}

	if d, err := parseExtendedDuration(spec); err == nil {
		return now.Add(-d), nil
	}

	if t, err := time.Parse(time.RFC3339, spec); err == nil {
		return t, nil
	}

	return time.Time{}, fmt.Errorf("unrecognised --since spec: %q (expected today, a duration like 1d/3h/2w, or an RFC3339 timestamp)", spec)
}

// parseExtendedDuration accepts Go's time.ParseDuration values PLUS bare
// integers followed by "d" (days) or "w" (weeks). Anything time.ParseDuration
// already understands (m, s, h, ms, µs, ns) is passed through.
func parseExtendedDuration(spec string) (time.Duration, error) {
	if len(spec) >= 2 {
		suffix := spec[len(spec)-1]
		body := spec[:len(spec)-1]
		switch suffix {
		case 'd':
			if n, err := strconv.Atoi(body); err == nil {
				return time.Duration(n) * 24 * time.Hour, nil
			}
		case 'w':
			if n, err := strconv.Atoi(body); err == nil {
				return time.Duration(n) * 7 * 24 * time.Hour, nil
			}
		}
	}
	return time.ParseDuration(spec)
}
