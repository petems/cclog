package summariser

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/petems/claudger/internal/domain"
	"github.com/petems/claudger/internal/parser"
)

// SessionMeta captures the metadata we need to render or hand off a single
// session to the summariser template / API path. It intentionally omits the
// full message body — callers who need it re-parse the file.
type SessionMeta struct {
	Path      string
	SessionID string
	Project   string
	Title     string
	StartedAt time.Time
	EndedAt   time.Time
	MsgCount  int
	Tools     []string
}

// Discover walks `root` recursively and returns metadata for every .jsonl
// file whose mtime falls at or after `since`. Files that fail to parse are
// skipped silently — a bad session shouldn't drop the whole digest — but
// walk-level errors are returned. A non-existent root is treated as "no
// sessions" (empty slice, nil error) so first-run users of `summarise` in a
// directory Claude Code has never touched get a helpful empty digest rather
// than a bare stat error.
func Discover(root string, since time.Time) ([]SessionMeta, error) {
	if _, err := os.Stat(root); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("root %s: %w", root, err)
	}

	var metas []SessionMeta
	walkErr := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if filepath.Ext(path) != ".jsonl" {
			return nil
		}

		info, statErr := d.Info()
		if statErr != nil {
			return nil
		}
		if info.ModTime().Before(since) {
			return nil
		}

		meta, parseErr := describe(path)
		if parseErr != nil {
			return nil
		}
		metas = append(metas, meta)
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}

	return metas, nil
}

func describe(path string) (SessionMeta, error) {
	log, err := parser.ParseJSONLFile(path)
	if err != nil {
		return SessionMeta{}, err
	}
	if len(log.Messages) == 0 {
		return SessionMeta{}, fmt.Errorf("empty session")
	}

	meta := SessionMeta{
		Path:      path,
		SessionID: sessionIDFromPath(path),
		Project:   projectFromPath(path),
		Title:     domain.ExtractTitle(log),
		MsgCount:  len(log.Messages),
		Tools:     collectToolNames(log),
	}
	meta.StartedAt, meta.EndedAt = spanFromMessages(log.Messages)
	return meta, nil
}

func sessionIDFromPath(path string) string {
	base := filepath.Base(path)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// projectFromPath reverses Claude Code's CWD → dir-name encoding: it takes
// the parent directory's name (e.g. "-home-user-cclog") and replaces the
// dashes with slashes to recover the original path (e.g. "/home/user/cclog").
// If the parent isn't in that encoded form, return it verbatim so callers
// still get something useful.
func projectFromPath(path string) string {
	parent := filepath.Base(filepath.Dir(path))
	if strings.HasPrefix(parent, "-") {
		return strings.ReplaceAll(parent, "-", "/")
	}
	return parent
}

func spanFromMessages(msgs []domain.Message) (time.Time, time.Time) {
	var start, end time.Time
	for _, m := range msgs {
		if m.Timestamp.IsZero() {
			continue
		}
		if start.IsZero() || m.Timestamp.Before(start) {
			start = m.Timestamp
		}
		if m.Timestamp.After(end) {
			end = m.Timestamp
		}
	}
	return start, end
}

// collectToolNames returns the set of tool names invoked across a session,
// preserving first-encounter order. Bash usage tends to dominate; the count
// per tool is left to the caller.
func collectToolNames(log *domain.ConversationLog) []string {
	seen := map[string]struct{}{}
	var order []string
	for _, m := range log.Messages {
		msgMap, ok := m.Message.(map[string]interface{})
		if !ok {
			continue
		}
		contentArr, ok := msgMap["content"].([]interface{})
		if !ok {
			continue
		}
		for _, item := range contentArr {
			itemMap, ok := item.(map[string]interface{})
			if !ok {
				continue
			}
			if t, _ := itemMap["type"].(string); t == "tool_use" {
				name, _ := itemMap["name"].(string)
				if name == "" {
					continue
				}
				if _, ok := seen[name]; ok {
					continue
				}
				seen[name] = struct{}{}
				order = append(order, name)
			}
		}
	}
	return order
}
