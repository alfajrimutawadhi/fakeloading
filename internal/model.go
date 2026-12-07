package internal

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const tickInterval = 100 * time.Millisecond

type Config struct {
	Duration time.Duration
	Speed    string
	Bars     int
	NoColor  bool
	Quiet    bool
	Seed     int64
}

type speedProfile struct {
	Factor   float64
	LogEvery time.Duration
}

func speedFor(name string) (speedProfile, bool) {
	switch name {
	case "slow":
		return speedProfile{Factor: 0.5, LogEvery: 2200 * time.Millisecond}, true
	case "normal":
		return speedProfile{Factor: 1.0, LogEvery: 1100 * time.Millisecond}, true
	case "fast":
		return speedProfile{Factor: 2.0, LogEvery: 480 * time.Millisecond}, true
	case "turbo":
		return speedProfile{Factor: 4.0, LogEvery: 140 * time.Millisecond}, true
	}
	return speedProfile{}, false
}

func SpeedValid(name string) bool {
	_, ok := speedFor(name)
	return ok
}

type logEntry struct {
	ts    string
	level string
	text  string
}

type Model struct {
	cfg      Config
	gen      *Generator
	tasks    []*Task
	bars     []progress.Model
	spinner  spinner.Model
	logs     []logEntry
	scroll   int
	maxLogs  int
	start    time.Time
	last     time.Time
	elapsed  time.Duration
	logAcc   time.Duration
	logEvery time.Duration
	factor   float64
	width    int
	height   int
	taskDone int
	retries  int
	tokens   int64
	done     bool
	quitting bool
	runID    string
	styles   Styles
}

const logBufferCap = 1000

func NewModel(cfg Config) Model {
	sp, _ := speedFor(cfg.Speed)
	m := Model{
		cfg:      cfg,
		gen:      NewGenerator(cfg.Seed),
		factor:   sp.Factor,
		logEvery: sp.LogEvery,
		spinner:  spinner.New(spinner.WithSpinner(spinner.Dot)),
		width:    80,
		height:   24,
		maxLogs:  8,
		styles:   NewStyles(cfg.NoColor),
		start:    time.Now(),
		last:     time.Now(),
	}
	spans := [][2]int{{1, 3}, {3, 6}, {6, 30}, {6, 30}, {6, 30}}
	for i := 0; i < cfg.Bars; i++ {
		lo, hi := spans[i][0], spans[i][1]
		m.tasks = append(m.tasks, NewTaskRange(m.gen, sp.Factor, lo, hi))
	}
	m.runID = fmt.Sprintf("%06x", m.gen.Int(0x1000000))
	if !cfg.NoColor {
		for i := 0; i < cfg.Bars; i++ {
			m.bars = append(m.bars, progress.New(
				progress.WithWidth(30),
				progress.WithoutPercentage(),
				progress.WithScaledGradient("#5A56E0", "#EE6FF8"),
			))
		}
	}
	return m
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, tickCmd(tickInterval))
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			m.quitting = true
			return m, tea.Quit
		case "up", "k":
			m.scrollUp(1)
			return m, nil
		case "down", "j":
			m.scrollDown(1)
			return m, nil
		case "pgup":
			m.scrollUp(halfPage(m.maxLogs))
			return m, nil
		case "pgdn":
			m.scrollDown(halfPage(m.maxLogs))
			return m, nil
		case "home":
			m.scrollUp(1 << 30)
			return m, nil
		case "end", "g":
			m.scroll = 0
			return m, nil
		}
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		used := 5 + m.cfg.Bars
		if m.cfg.Quiet {
			used = 1
		}
		m.maxLogs = clamp(msg.Height-used, 3, msg.Height)
		return m, nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	case tickMsg:
		return m.updateTick(time.Time(msg))
	}
	return m, nil
}

func (m *Model) updateTick(now time.Time) (tea.Model, tea.Cmd) {
	dt := now.Sub(m.last)
	if dt <= 0 {
		dt = time.Millisecond
	}
	m.last = now
	m.elapsed += dt
	simDt := time.Duration(float64(dt) * m.factor)

	for i, t := range m.tasks {
		if t.retryAt > 0 && !t.retried && t.Percent >= t.retryAt {
			t.retried = true
			m.retries++
			t.total += time.Duration(float64(t.total) * (0.15 + m.gen.Float64()*0.2))
			m.pushLog("WARN", m.gen.RetryLine(t.Name, 1, 3, 120+m.gen.Int(1800)))
		}
		if t.Advance(simDt) {
			m.taskDone++
			secs := t.total.Seconds() * m.factor
			m.pushLog("INFO", m.gen.DoneLine(t.Name, secs, retriesOf(t)))
			m.tasks[i] = NewTask(m.gen, m.factor)
		}
	}

	m.logAcc += dt
	n := int(m.logAcc / m.logEvery)
	if n > 3 {
		n = 3
	}
	for k := 0; k < n; k++ {
		level, text := m.gen.LogLine()
		m.pushLog(level, text)
		m.tokens += int64(30 + m.gen.Int(600))
	}
	if n > 0 {
		m.logAcc -= time.Duration(n) * m.logEvery
	}

	if m.cfg.Duration > 0 && m.elapsed >= m.cfg.Duration {
		m.done = true
		return m, tea.Quit
	}
	return m, tickCmd(tickInterval)
}

func retriesOf(t *Task) int {
	if t.retried {
		return 1
	}
	return 0
}

func (m *Model) pushLog(level, text string) {
	ts := m.start.Add(m.elapsed).Format("15:04:05")
	m.logs = append(m.logs, logEntry{ts: ts, level: level, text: text})
	if len(m.logs) > logBufferCap {
		m.logs = m.logs[len(m.logs)-logBufferCap:]
	}
	if m.scroll > len(m.logs)-1 {
		m.scroll = len(m.logs) - 1
	}
	if m.scroll < 0 {
		m.scroll = 0
	}
}

func (m *Model) scrollUp(n int) {
	maxScroll := len(m.logs) - m.maxLogs
	if maxScroll < 0 {
		maxScroll = 0
	}
	m.scroll += n
	if m.scroll > maxScroll {
		m.scroll = maxScroll
	}
}

func (m *Model) scrollDown(n int) {
	m.scroll -= n
	if m.scroll < 0 {
		m.scroll = 0
	}
}

func halfPage(n int) int {
	h := n / 2
	if h < 1 {
		return 1
	}
	return h
}

func (m *Model) visibleLogs() []logEntry {
	end := len(m.logs) - m.scroll
	if end < 0 {
		end = 0
	}
	start := end - m.maxLogs
	if start < 0 {
		start = 0
	}
	return m.logs[start:end]
}

func (m *Model) View() string {
	if m.done || m.quitting {
		return ""
	}
	var b strings.Builder
	bodyLines := 0
	if !m.cfg.Quiet {
		var head strings.Builder
		head.WriteString(m.headerView())
		head.WriteString("\n\n")
		for i, t := range m.tasks {
			head.WriteString(m.barView(i, t))
			head.WriteString("\n")
		}
		head.WriteString("\n")
		head.WriteString(m.topRule())
		head.WriteString("\n")
		bodyLines += countLines(head.String())
		b.WriteString(head.String())
	}
	for _, e := range m.visibleLogs() {
		b.WriteString(m.logView(e))
		b.WriteString("\n")
		bodyLines++
	}
	if !m.cfg.Quiet {
		// Pad so the footer stays pinned to the bottom terminal line.
		if target := m.height - 1; target > bodyLines {
			b.WriteString(strings.Repeat("\n", target-bodyLines))
		}
		b.WriteString(m.footerRule())
	}
	return b.String()
}

func countLines(s string) int {
	n := strings.Count(s, "\n")
	if len(s) > 0 && !strings.HasSuffix(s, "\n") {
		n++
	}
	return n
}

func (m *Model) headerView() string {
	left := m.styles.Title.Render("ai-processing") + m.styles.Dim.Render(" · run "+m.runID+" · ") + m.spinner.View()
	elapsed := fmt.Sprintf("elapsed %s", FormatClock(m.elapsed))
	var right string
	if m.cfg.Duration > 0 {
		rem := m.cfg.Duration - m.elapsed
		if rem < 0 {
			rem = 0
		}
		right = elapsed + m.styles.Dim.Render(fmt.Sprintf(" · remaining %s", FormatClock(rem)))
	} else {
		right = elapsed + m.styles.Dim.Render(" · ∞")
	}
	return padLine(left, right, m.width)
}

func (m *Model) barView(i int, t *Task) string {
	name := padRight(truncate(t.Name, 36), 37)
	p := clampF(t.Percent, 0, 1)
	var bar string
	if i < len(m.bars) {
		bar = m.bars[i].ViewAs(p)
	} else {
		bar = plainBar(p, 30)
	}
	pct := fmt.Sprintf("%3.0f%%", p*100)
	return m.styles.Dim.Render(name) + " " + bar + "  " + m.styles.Faint.Render(pct)
}

func (m *Model) logView(e logEntry) string {
	var lvl string
	switch e.level {
	case "WARN":
		lvl = m.styles.Warn.Render(padRight(e.level, 5))
	case "ERROR":
		lvl = m.styles.Err.Render(padRight(e.level, 5))
	case "DEBUG":
		lvl = m.styles.Debug.Render(padRight(e.level, 5))
	default:
		lvl = m.styles.Info.Render(padRight(e.level, 5))
	}
	text := e.text
	if m.width > 24 {
		text = truncate(text, m.width-16)
	}
	return m.styles.Faint.Render(e.ts) + " " + lvl + " " + text
}

func (m *Model) topRule() string {
	label := "logs"
	if m.scroll > 0 {
		label = fmt.Sprintf("logs · paused (-%d)", m.scroll)
	}
	left := "── " + label + " "
	hint := " ↑↓ scroll · End = live"
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(hint)
	if gap < 1 {
		return m.styles.Dim.Render(left + hint)
	}
	return m.styles.Dim.Render(left) + m.styles.Faint.Render(strings.Repeat("─", gap)) + m.styles.Dim.Render(hint)
}

func (m *Model) footerRule() string {
	stats := fmt.Sprintf("%d %s · %s tokens streamed · %d %s · Ctrl+C/q to stop",
		m.taskDone, plural(m.taskDone, "task done", "tasks done"),
		comma(int(m.tokens)), m.retries, plural(m.retries, "retry", "retries"))
	left := m.styles.OK.Render("✔ ") + m.styles.Faint.Render(stats)
	prefix := "── "
	fill := m.width - lipgloss.Width(prefix) - lipgloss.Width(left) - 1
	if fill < 1 {
		return m.styles.Dim.Render(prefix) + left
	}
	return m.styles.Dim.Render(prefix) + left + m.styles.Faint.Render(" "+strings.Repeat("─", fill))
}

func (m *Model) SummaryString() string {
	var head string
	if m.done {
		head = m.styles.OK.Render("✔ run completed")
	} else {
		head = m.styles.Err.Render("■ run interrupted")
	}
	stats := fmt.Sprintf("%s elapsed · %d %s · %s tokens streamed · %d %s",
		FormatClock(m.elapsed), m.taskDone, plural(m.taskDone, "task done", "tasks done"),
		comma(int(m.tokens)), m.retries, plural(m.retries, "retry", "retries"))
	return "  " + head + m.styles.Faint.Render(" — "+stats)
}

func padLine(left, right string, width int) string {
	gap := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return left + strings.Repeat(" ", gap) + right
}

func plainBar(p float64, width int) string {
	filled := int(p*float64(width) + 0.5)
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled)
}

func padRight(s string, n int) string {
	if w := len([]rune(s)); w < n {
		return s + strings.Repeat(" ", n-w)
	}
	return s
}

func truncate(s string, n int) string {
	if n <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n == 1 {
		return "…"
	}
	return string(r[:n-1]) + "…"
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func plural(n int, singular, pluralForm string) string {
	if n == 1 {
		return singular
	}
	return pluralForm
}

func clampF(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
