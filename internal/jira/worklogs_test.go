package jira

import (
	"testing"
	"time"
)

func TestNormalizeWorklogTime(t *testing.T) {
	for input, want := range map[string]string{"1h": "1h", " 1H 30m ": "1h 30m", "1.5h": "1.5h", "1w 2d": "1w 2d"} {
		if got, err := NormalizeWorklogTime(input); err != nil || got != want {
			t.Errorf("%q: got %q, %v", input, got, err)
		}
	}
	for _, input := range []string{"", "60", "0h", "-1h", "1 h", "1s", "abc"} {
		if _, err := NormalizeWorklogTime(input); err == nil {
			t.Errorf("%q: expected an error", input)
		}
	}
}

func TestNormalizeWorklogStarted(t *testing.T) {
	tehran := time.FixedZone("Tehran", 3*3600+1800)
	got, err := NormalizeWorklogStarted("2026-12-30 15:05", tehran)
	if err != nil || got != "2026-12-30T15:05:00.000+0330" {
		t.Fatalf("got %q, %v", got, err)
	}
	if got, err := NormalizeWorklogStarted("", tehran); err != nil || got != "" {
		t.Fatalf("empty: got %q, %v", got, err)
	}
	if _, err := NormalizeWorklogStarted("yesterday", tehran); err == nil {
		t.Fatal("expected an error")
	}
}
