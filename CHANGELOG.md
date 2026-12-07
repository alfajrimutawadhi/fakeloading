# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-12-07

First release.

### Added

- Fake AI/LLM loading dashboard in the terminal: spinner, elapsed/remaining header, 0–5 progress bars, scrolling log window
- Human-friendly `--duration` (`1h`, `45m`, `1h30m`, `2d12h`, `90s`); omit/`0`/`inf` runs forever until Ctrl+C
- AI-themed log message engine with weighted levels (INFO/DEBUG/WARN/ERROR) and plausible vocabulary (models, vector stores, GPUs, agent tool calls, retries)
- Fake task lifecycle: spawn → progress → done/retry → respawn, with live counters
- Speed profiles: `slow`, `normal`, `fast`, `turbo`
- `--quiet` (log lines only) and `--no-color` modes
- Graceful exit summary (elapsed, tasks done, tokens streamed, retries)
- Cross-platform builds: darwin/linux/windows × amd64/arm64 via `make build-all`
- Windows-friendly build tooling: `make build` produces `bin/fakeloading.exe` on Windows (`bin/fakeloading` on macOS/Linux); the Makefile works with GNU make under cmd.exe/PowerShell as well as on Unix (portable version detection, no `sed`/`2>/dev/null`/env-prefix recipes)
- Automated release workflow attaching all 6 platform binaries to GitHub Releases
- README with per-OS install instructions (macOS, Linux, Windows/PowerShell) and "Update" and "Uninstall" sections
- Unit tests for the duration parser and message generator
