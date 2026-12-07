package internal

import (
	"testing"
	"time"
)

func TestParseDuration(t *testing.T) {
	cases := []struct {
		in   string
		want time.Duration
		ok   bool
	}{
		{"1h", time.Hour, true},
		{"45m", 45 * time.Minute, true},
		{"1h30m", 90 * time.Minute, true},
		{"90s", 90 * time.Second, true},
		{"2d12h", 60 * time.Hour, true},
		{"1.5h", 90 * time.Minute, true},
		{"0.5m", 30 * time.Second, true},
		{"0", 0, true},
		{"inf", 0, true},
		{"INFINITE", 0, true},
		{"forever", 0, true},
		{"∞", 0, true},
		{"  1h ", time.Hour, true},
		{"", 0, false},
		{"5x", 0, false},
		{"h", 0, false},
		{"1", 0, false},
		{"1h30", 0, false},
		{"-1h", 0, false},
		{"1 h", 0, false},
	}
	for _, c := range cases {
		got, err := ParseDuration(c.in)
		if c.ok {
			if err != nil {
				t.Errorf("ParseDuration(%q) unexpected error: %v", c.in, err)
				continue
			}
			if got != c.want {
				t.Errorf("ParseDuration(%q) = %v, want %v", c.in, got, c.want)
			}
		} else if err == nil {
			t.Errorf("ParseDuration(%q) expected error, got %v", c.in, got)
		}
	}
}

func TestFormatClock(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{0, "00:00:00"},
		{90 * time.Second, "00:01:30"},
		{90*time.Second + 900*time.Millisecond, "00:01:30"},
		{time.Hour + 2*time.Minute + 3*time.Second, "01:02:03"},
		{25 * time.Hour, "25:00:00"},
		{-5 * time.Second, "00:00:00"},
	}
	for _, c := range cases {
		if got := FormatClock(c.d); got != c.want {
			t.Errorf("FormatClock(%v) = %q, want %q", c.d, got, c.want)
		}
	}
}
