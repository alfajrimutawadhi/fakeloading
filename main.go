package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/alfajrimutawadhi/fakeloading/internal"
	"github.com/alfajrimutawadhi/fakeloading/internal/keepawake"
	tea "github.com/charmbracelet/bubbletea"
)

var version = "dev"

const usageText = `fakeloading — fake AI loading views & process logs for your terminal

Usage:
  fakeloading [flags]

Flags:
  -d, --duration <dur>   Run for a fixed duration then exit (e.g. 1h, 45m, 1h30m, 90s).
                         Omit, "0" or "inf" to run forever until Ctrl+C.
  -s, --speed <speed>    Log & task speed: slow | normal | fast | turbo (default "normal")
  -b, --bars <n>         Number of progress bars, 0-5 (default 3)
      --no-color         Disable colored output
  -q, --quiet            Hide header, bars and footer; log lines only
  -v, --version          Print version
  -h, --help             Show this help

Examples:
  fakeloading                        infinite until Ctrl+C
  fakeloading --duration=1h          auto-exit after one hour
  fakeloading -d 1h30m -b 5 -s fast  90 minutes, five bars, fast

Keys:
  q / Ctrl+C              stop
  ↑ / ↓ (or k / j)        scroll the log panel
  PgUp / PgDn             scroll half a page
  Home / End              jump to oldest / resume live
`

func main() {
	fs := flag.NewFlagSet("fakeloading", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var durationStr, speed string
	var bars int
	var noColor, quiet, showVersion, help bool

	fs.StringVar(&durationStr, "duration", "", "run duration (1h, 45m, 1h30m); omit/0 = infinite")
	fs.StringVar(&durationStr, "d", "", "shorthand for --duration")
	fs.StringVar(&speed, "speed", "normal", "log speed: slow|normal|fast|turbo")
	fs.StringVar(&speed, "s", "normal", "shorthand for --speed")
	fs.IntVar(&bars, "bars", 3, "number of progress bars (0-5)")
	fs.IntVar(&bars, "b", 3, "shorthand for --bars")
	fs.BoolVar(&noColor, "no-color", false, "disable colored output")
	fs.BoolVar(&quiet, "quiet", false, "hide header, bars and footer")
	fs.BoolVar(&quiet, "q", false, "shorthand for --quiet")
	fs.BoolVar(&showVersion, "version", false, "print version")
	fs.BoolVar(&showVersion, "v", false, "shorthand for --version")
	fs.BoolVar(&help, "help", false, "show help")
	fs.BoolVar(&help, "h", false, "show help")

	if err := fs.Parse(os.Args[1:]); err != nil {
		fmt.Fprint(os.Stderr, usageText)
		os.Exit(2)
	}
	if help {
		fmt.Print(usageText)
		return
	}
	if showVersion {
		fmt.Println("fakeloading " + version)
		return
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "fakeloading: unexpected argument %q\n\n", fs.Arg(0))
		fmt.Fprint(os.Stderr, usageText)
		os.Exit(2)
	}

	var duration time.Duration
	if strings.TrimSpace(durationStr) != "" {
		var err error
		duration, err = internal.ParseDuration(durationStr)
		if err != nil {
			fmt.Fprintf(os.Stderr, "fakeloading: invalid --duration %q: %v\n\n", durationStr, err)
			fmt.Fprint(os.Stderr, usageText)
			os.Exit(2)
		}
	}
	if !internal.SpeedValid(speed) {
		fmt.Fprintf(os.Stderr, "fakeloading: invalid --speed %q (choose: slow, normal, fast, turbo)\n\n", speed)
		fmt.Fprint(os.Stderr, usageText)
		os.Exit(2)
	}
	if bars < 0 || bars > 5 {
		fmt.Fprintf(os.Stderr, "fakeloading: --bars must be between 0 and 5\n\n")
		fmt.Fprint(os.Stderr, usageText)
		os.Exit(2)
	}

	cfg := internal.Config{
		Duration: duration,
		Speed:    speed,
		Bars:     bars,
		NoColor:  noColor,
		Quiet:    quiet,
		Seed:     time.Now().UnixNano(),
	}
	m := internal.NewModel(cfg)
	p := tea.NewProgram(&m, tea.WithAltScreen())

	// Hold the display awake for the whole run (Ctrl+C / exit releases it).
	awakeCtx, stopKeepAwake := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopKeepAwake()
	go func() {
		if err := keepawake.Start(awakeCtx); err != nil {
			fmt.Fprintln(os.Stderr, "fakeloading: keep-awake unavailable:", err)
		}
	}()

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "fakeloading: %v\n", err)
		os.Exit(1)
	}
	fmt.Println(m.SummaryString())
}
