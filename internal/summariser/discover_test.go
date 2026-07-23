package summariser

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/petems/claudger/internal/testutil"
)

// TestDiscover_MTimeFilter verifies that Discover only returns sessions
// whose mtime is at or after the cutoff.
func TestDiscover_MTimeFilter(t *testing.T) {
	root := t.TempDir()
	old := filepath.Join(root, "old.jsonl")
	fresh := filepath.Join(root, "fresh.jsonl")

	// Two minimal but valid JSONL rows (a real user message).
	body := `{"parentUuid":null,"type":"user","message":{"role":"user","content":"hi"},"uuid":"u1","timestamp":"2025-01-01T00:00:00Z"}` + "\n"
	if err := os.WriteFile(old, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fresh, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}

	// Age `old` by two days and freshen `fresh` to now.
	twoDaysAgo := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(old, twoDaysAgo, twoDaysAgo); err != nil {
		t.Fatal(err)
	}
	nowish := time.Now()
	if err := os.Chtimes(fresh, nowish, nowish); err != nil {
		t.Fatal(err)
	}

	// Cutoff: 24h ago → only `fresh` should survive.
	cutoff := time.Now().Add(-24 * time.Hour)
	metas, err := Discover(root, cutoff)
	testutil.Diff(t, false, err != nil)
	if len(metas) != 1 {
		t.Fatalf("expected 1 meta, got %d", len(metas))
	}
	testutil.Diff(t, fresh, metas[0].Path)
}

func TestDiscover_ProjectDecoded(t *testing.T) {
	root := t.TempDir()
	encoded := filepath.Join(root, "-home-user-example")
	if err := os.MkdirAll(encoded, 0755); err != nil {
		t.Fatal(err)
	}
	session := filepath.Join(encoded, "session-1.jsonl")
	body := `{"parentUuid":null,"type":"user","message":{"role":"user","content":"hi"},"uuid":"u1","timestamp":"2025-01-01T00:00:00Z"}` + "\n"
	if err := os.WriteFile(session, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}

	metas, err := Discover(root, time.Unix(0, 0))
	testutil.Diff(t, false, err != nil)
	if len(metas) != 1 {
		t.Fatalf("expected 1 meta, got %d", len(metas))
	}
	testutil.Diff(t, "/home/user/example", metas[0].Project)
	testutil.Diff(t, "session-1", metas[0].SessionID)
}

func TestRenderTemplate_SessionsRendered(t *testing.T) {
	now := time.Date(2026, 7, 23, 18, 0, 0, 0, time.UTC)
	since := time.Date(2026, 7, 23, 0, 0, 0, 0, time.UTC)
	metas := []SessionMeta{{
		Path:      "/tmp/x.jsonl",
		SessionID: "abc",
		Project:   "/home/user/proj",
		Title:     "wrote tests",
		StartedAt: time.Date(2026, 7, 23, 9, 0, 0, 0, time.UTC),
		EndedAt:   time.Date(2026, 7, 23, 11, 0, 0, 0, time.UTC),
		MsgCount:  42,
		Tools:     []string{"Bash", "Edit"},
	}}
	out := RenderTemplate(metas, since, now)
	for _, want := range []string{
		"# Summary — 2026-07-23",
		"Sessions:** 1",
		"## wrote tests",
		"**Project:** `/home/user/proj`",
		"**Session:** `abc`",
		"**Messages:** 42",
		"Bash, Edit",
	} {
		if !contains(out, want) {
			t.Errorf("RenderTemplate missing %q\n--- output ---\n%s", want, out)
		}
	}
}

func TestRenderTemplate_EmptyWindow(t *testing.T) {
	out := RenderTemplate(nil, time.Now(), time.Now())
	if !contains(out, "_No sessions in this window._") {
		t.Errorf("expected empty-window message, got: %s", out)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || indexOf(s, substr) >= 0)
}

func indexOf(s, substr string) int {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
