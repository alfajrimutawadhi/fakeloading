package internal

import (
	"fmt"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestMaxLogsFollowsTerminalHeight(t *testing.T) {
	cases := []struct {
		name    string
		cfg     Config
		rows    int
		wantMax int
	}{
		{"tall terminal", Config{Bars: 3, Speed: "normal"}, 60, 52},
		{"standard 24 rows", Config{Bars: 3, Speed: "normal"}, 24, 16},
		{"five bars", Config{Bars: 5, Speed: "normal"}, 40, 30},
		{"no bars", Config{Bars: 0, Speed: "normal"}, 40, 35},
		{"quiet tall", Config{Bars: 3, Speed: "normal", Quiet: true}, 60, 59},
		{"tiny terminal floors at 3", Config{Bars: 3, Speed: "normal"}, 6, 3},
	}
	for _, c := range cases {
		cfg := c.cfg
		cfg.Seed = 1
		m := NewModel(cfg)
		start := time.Now()
		m.last = start
		m.Update(tea.WindowSizeMsg{Width: 120, Height: c.rows})
		if m.maxLogs != c.wantMax {
			t.Errorf("%s: maxLogs = %d, want %d", c.name, m.maxLogs, c.wantMax)
		}
	}
}

func TestLogScrolling(t *testing.T) {
	cfg := Config{Bars: 1, Speed: "normal", Seed: 3}
	m := NewModel(cfg)
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	if m.maxLogs != 18 {
		t.Fatalf("maxLogs = %d, want 18", m.maxLogs)
	}
	for i := 0; i < 30; i++ {
		m.pushLog("INFO", fmt.Sprintf("line %d", i))
	}

	vis := m.visibleLogs()
	if len(vis) != 18 || vis[17].text != "line 29" {
		t.Fatalf("live view: len=%d last=%q, want 18 lines ending at line 29", len(vis), vis[len(vis)-1].text)
	}

	m.Update(tea.KeyMsg{Type: tea.KeyUp})
	if m.scroll != 1 {
		t.Fatalf("scroll after up = %d, want 1", m.scroll)
	}
	if m.visibleLogs()[17].text != "line 28" {
		t.Fatalf("scrolled view last = %q, want line 28", m.visibleLogs()[17].text)
	}

	m.Update(tea.KeyMsg{Type: tea.KeyHome})
	if m.scroll != 12 {
		t.Fatalf("scroll after home = %d, want 12 (30-18)", m.scroll)
	}
	if m.visibleLogs()[0].text != "line 0" {
		t.Fatalf("top view first = %q, want line 0", m.visibleLogs()[0].text)
	}

	m.Update(tea.KeyMsg{Type: tea.KeyEnd})
	if m.scroll != 0 {
		t.Fatalf("scroll after end = %d, want 0 (live)", m.scroll)
	}

	m.Update(tea.KeyMsg{Type: tea.KeyPgUp})
	if m.scroll != halfPage(18) {
		t.Fatalf("scroll after pgup = %d, want %d", m.scroll, halfPage(18))
	}
}
