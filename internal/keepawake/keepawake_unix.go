//go:build !windows

// Package keepawake prevents the display (monitor) from sleeping while the
// program runs. It is non-interactive: start it with a context and it holds
// the platform's display-sleep inhibitor until the context is cancelled or
// the process exits.
//
//   - darwin: spawns `caffeinate -d` (display sleep only) as a child.
//   - linux/bsd: X11 -> `xset s off` + `xset -dpms` (restored on exit);
//     fallback -> `systemd-inhibit --what=sleep:idle` (blocks suspend, not blanking).
package keepawake

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
)

// Start blocks display sleep until ctx is cancelled. It returns when the
// inhibitor is released (ctx done, child exit) or an error prevents setup.
func Start(ctx context.Context) error {
	switch runtime.GOOS {
	case "darwin":
		return caffeinate(ctx)
	default:
		return unix(ctx)
	}
}

// caffeinate keeps the display awake on macOS via `caffeinate -d`.
func caffeinate(ctx context.Context) error {
	if _, err := exec.LookPath("caffeinate"); err != nil {
		return fmt.Errorf("caffeinate not found in PATH")
	}
	cmd := exec.CommandContext(ctx, "caffeinate", "-d")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// unix keeps the display awake on X11 systems, falling back to
// systemd-inhibit (suspend/idle only) when X11 tooling is unavailable.
func unix(ctx context.Context) error {
	if os.Getenv("DISPLAY") != "" {
		if _, err := exec.LookPath("xset"); err == nil {
			return x11(ctx)
		}
	}
	if _, err := exec.LookPath("systemd-inhibit"); err == nil {
		cmd := exec.CommandContext(ctx, "systemd-inhibit", "--what=sleep:idle", "sleep", "infinity")
		return cmd.Run()
	}
	return fmt.Errorf("no display-sleep inhibitor: install xorg-xset (X11) or systemd-inhibit")
}

// x11 disables screen blanking and DPMS, waits for ctx, then restores both.
func x11(ctx context.Context) error {
	if err := exec.Command("xset", "s", "off").Run(); err != nil {
		return fmt.Errorf("xset s off: %w", err)
	}
	if err := exec.Command("xset", "-dpms").Run(); err != nil {
		return fmt.Errorf("xset -dpms: %w", err)
	}
	restore := func() {
		_ = exec.Command("xset", "s", "on").Run()
		_ = exec.Command("xset", "+dpms").Run()
	}
	done := make(chan struct{})
	go func() {
		<-ctx.Done()
		restore()
		close(done)
	}()
	<-done
	return nil
}
