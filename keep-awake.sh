#!/usr/bin/env bash
# keep-awake.sh — prevent monitor sleep while this runs. Stop with Ctrl+C.
# Usage:
#   ./keep-awake.sh              # block display sleep until Ctrl+C
#   ./keep-awake.sh -- <cmd ...> # run <cmd>, keep display awake until it exits
# Flags kept: code verbatim, paths exact. macOS: caffeinate. Linux: xset/systemd-inhibit. Windows (MSYS/Cygwin): keep-awake.ps1.
set -u
OS="${OSTYPE:-$(uname -s | tr '[:upper:]' '[:lower:]')}"
has_cmd() { command -v "$1" >/dev/null 2>&1; }

run_wrapped() { # keep awake while a command runs
  if has_cmd systemd-inhibit; then
    exec systemd-inhibit --what=sleep:idle "$@"
  fi
  "$@" & local pid=$!
  trap 'kill "$pid" 2>/dev/null' INT TERM
  wait "$pid"
}

case "$OS" in
  darwin*)
    # -d = prevent display (monitor) sleep only
    if [ $# -gt 1 ] && [ "$1" = "--" ]; then shift; caffeinate -d "$@"; else caffeinate -d; fi
    ;;
  msys*|cygwin*|mingw*)
    exec powershell.exe -NoProfile -ExecutionPolicy Bypass -File "$(cd "$(dirname "$0")" && pwd -W)/keep-awake.ps1"
    ;;
  linux*|*bsd*|solaris*)
    if [ $# -gt 1 ] && [ "$1" = "--" ]; then shift; run_wrapped "$@"; exit $?; fi
    if [ -n "${DISPLAY:-}" ] && has_cmd xset; then
      trap 'xset s on; xset +dpms' INT TERM
      xset s off && xset -dpms
      echo "X11 blanking + DPMS off. Ctrl+C to restore."
      while sleep 3600; do :; done
    else
      echo "No X11 DISPLAY/xset (Wayland or headless)." >&2
      if has_cmd systemd-inhibit; then
        echo "Fallback: systemd-inhibit blocks suspend/idle, not screen blank." >&2
        exec systemd-inhibit --what=sleep:idle sleep infinity
      fi
      echo "Nothing to inhibit. Install xorg-xset or use a desktop session." >&2
      exit 1
    fi
    ;;
  *)
    echo "Unsupported OS: $OS" >&2
    exit 1
    ;;
esac
