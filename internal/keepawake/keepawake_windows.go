//go:build windows

// Package keepawake prevents the display (monitor) from sleeping while the
// program runs. On Windows it holds the ES_DISPLAY_REQUIRED execution state
// (refreshed every 60 s) until the context is cancelled; the state also
// clears automatically when the process exits.
package keepawake

import (
	"context"
	"fmt"
	"syscall"
	"time"
)

var (
	kernel32                = syscall.NewLazyDLL("kernel32.dll")
	setThreadExecutionState = kernel32.NewProc("SetThreadExecutionState")
)

const (
	esContinuous       = 0x80000000
	esDisplayRequired  = 0x00000002
)

// Start blocks display sleep until ctx is cancelled.
func Start(ctx context.Context) error {
	ret, _, _ := setThreadExecutionState.Call(esContinuous | esDisplayRequired)
	if ret == 0 {
		return fmt.Errorf("SetThreadExecutionState failed")
	}
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			setThreadExecutionState.Call(esContinuous) // restore
			return nil
		case <-ticker.C:
			// Refresh in case another tool cleared the assertion.
			setThreadExecutionState.Call(esContinuous | esDisplayRequired)
		}
	}
}
