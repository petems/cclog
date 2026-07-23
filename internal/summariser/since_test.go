package summariser

import (
	"testing"
	"time"

	"github.com/petems/claudger/internal/testutil"
)

func TestParseSince(t *testing.T) {
	// Fixed "now" so table entries are deterministic. 14:30 local so
	// "today" doesn't collapse to now.
	loc := time.FixedZone("UTC-5", -5*60*60)
	now := time.Date(2026, 7, 23, 14, 30, 0, 0, loc)

	tests := []struct {
		spec    string
		want    time.Time
		wantErr bool
	}{
		{"", time.Date(2026, 7, 23, 0, 0, 0, 0, loc), false},
		{"today", time.Date(2026, 7, 23, 0, 0, 0, 0, loc), false},
		{"TODAY", time.Date(2026, 7, 23, 0, 0, 0, 0, loc), false},
		{"1d", now.Add(-24 * time.Hour), false},
		{"3h", now.Add(-3 * time.Hour), false},
		{"2w", now.Add(-14 * 24 * time.Hour), false},
		{"30m", now.Add(-30 * time.Minute), false},
		{"2026-07-20T00:00:00Z", time.Date(2026, 7, 20, 0, 0, 0, 0, time.UTC), false},
		{"not a duration", time.Time{}, true},
	}
	for _, tc := range tests {
		got, err := ParseSince(tc.spec, now)
		if tc.wantErr {
			testutil.True(t, err != nil)
			continue
		}
		testutil.Diff(t, false, err != nil)
		if !got.Equal(tc.want) {
			t.Errorf("ParseSince(%q): want %v, got %v", tc.spec, tc.want, got)
		}
	}
}
