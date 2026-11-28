package internal

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestParseTimeOnlyTrustsTheLastWeek(t *testing.T) {
	now := time.Now().UTC()
	recent := now.Add(-time.Hour).Truncate(time.Second)
	if got := parseTime(recent.Format(time.RFC3339)); !got.Equal(recent) {
		t.Fatalf("recent time changed: %v", got)
	}
	for _, s := range []string{"", "garbage", "2001-01-01T00:00:00Z", now.Add(48 * time.Hour).Format(time.RFC3339),
		now.Add(-8 * 24 * time.Hour).Format(time.RFC3339)} {
		if got := parseTime(s); got.Sub(now).Abs() > time.Second {
			t.Errorf("%q: got %v, want now", s, got)
		}
	}
}

func TestClampProgressFloorsNegativePositions(t *testing.T) {
	if pos, done := clampProgress(-50, 600, true); pos != 0 || done {
		t.Fatalf("got %d %v", pos, done)
	}
	if pos, _ := clampProgress(-5, 0, false); pos != 0 {
		t.Fatalf("unknown duration: got %d", pos)
	}
}

func TestDeviceNameStaysValidUTF8(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.Header.Set("User-Agent", strings.Repeat("a", 59)+"日本語")
	name := deviceName(req)
	if !utf8.ValidString(name) || utf8.RuneCountInString(name) != 60 {
		t.Fatalf("got %q", name)
	}
}
