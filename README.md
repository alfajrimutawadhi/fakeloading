# fakeloading — fake AI loading screen for your terminal

Fake AI/LLM loading views and process logs for your terminal. A fake AI loading dashboard with spinner, progress bars, and plausible ML-ops logs — perfect for demos, screencasts, UI mockups, talks, or making it look like your machine is doing something very, very serious.

It also works great as an excuse to go to bed: launch it with `--duration=8h`, let the "AI progress" run overnight, and pretend you were waiting for it to finish while you were sleeping 😂

It renders a realistic "AI work in progress" dashboard: a spinner, live progress bars for fake tasks (model loading, embedding, fine-tuning), and a scrolling log window full of plausible LLM/ML-ops messages.

**Project page:** <https://alfajrimutawadhi.github.io/fakeloading/>

```
ai-processing · run 7f3a2c · ⣾        elapsed 00:03:12 · remaining 00:56:48

Loading model weights llama-3.1-70b    ████████████░░░░░░░░░░░░░░░░░░   41%
Embedding corpus → qdrant              █████░░░░░░░░░░░░░░░░░░░░░░░░░   22%
Running eval suite gsm8k               ███░░░░░░░░░░░░░░░░░░░░░░░░░░░   17%

── logs ──────────────────────────────── ↑↓ scroll · End = live
16:33:56 INFO  Streaming completion … 1,204 tokens (38 tok/s)
16:33:56 DEBUG Zero-copy read 57.3 GB from pod-7/shard-42
16:33:56 ERROR Vector store timeout (pinecone) · retrying
16:33:57 INFO  Speculative decoding accepted 59% of drafts
16:33:57 WARN  Context window 78% full — trimming history

── ✔ 9 tasks done · 9,519 tokens streamed · 2 retries · Ctrl+C/q to stop ──────
```

## Features

- **Infinite or timed runs** — run forever, or exit gracefully after `--duration=1h`
- **Plausible AI-flavored logs** — model weights, token streaming, vector stores, GPU stats, agent tool calls, retries (weighted levels: INFO / DEBUG / WARN / ERROR)
- **Live progress bars** — 0–5 bars bound to a fake task lifecycle: spawn → progress → done/retry → respawn
- **Adjustable speed** — from `slow` (calm demo) to `turbo` (chaotic training cluster)
- **Scrollable log panel** — the logs live in their own section between two rules; scroll with `↑`/`↓` (or `k`/`j`), `PgUp`/`PgDn` for half pages, `End` to resume live tailing (1,000-line history buffer)
- **Cross-platform** — single static binaries for macOS, Linux, and Windows (amd64/arm64)
- **Full-screen TUI** — runs in the terminal's alternate screen buffer (like opencode/vim): your prompt and history stay hidden while it runs and are restored untouched on exit. The log window flexes to fill your terminal — more rows, more visible history

## Install

**With Go (any platform):**

```bash
go install github.com/alfajrimutawadhi/fakeloading@latest
```

**Prebuilt binaries:** download from [GitHub Releases](https://github.com/alfajrimutawadhi/fakeloading/releases/latest):

**macOS:**

```bash
# Apple Silicon example — pick the file matching your arch
curl -fsSL -o fakeloading \
  https://github.com/alfajrimutawadhi/fakeloading/releases/latest/download/fakeloading-darwin-arm64
chmod +x fakeloading
sudo mv fakeloading /usr/local/bin/
```

**Linux:**

```bash
# amd64 example — pick the file matching your arch
curl -fsSL -o fakeloading \
  https://github.com/alfajrimutawadhi/fakeloading/releases/latest/download/fakeloading-linux-amd64
chmod +x fakeloading
sudo mv fakeloading /usr/local/bin/
```

**Windows** (PowerShell):

```powershell
# amd64 example — pick the file matching your arch
Invoke-WebRequest -OutFile fakeloading.exe `
  https://github.com/alfajrimutawadhi/fakeloading/releases/latest/download/fakeloading-windows-amd64.exe

# move it to any folder on your PATH (create it first if needed)
New-Item -ItemType Directory -Force "$env:USERPROFILE\bin" | Out-Null
Move-Item fakeloading.exe "$env:USERPROFILE\bin"

# if that folder is new, add it to your user PATH (reopen the terminal afterwards)
[Environment]::SetEnvironmentVariable(
  "Path",
  [Environment]::GetEnvironmentVariable("Path", "User") + ";$env:USERPROFILE\bin",
  "User")
```

Available binaries:

```
fakeloading-darwin-amd64       fakeloading-linux-amd64       fakeloading-windows-amd64.exe
fakeloading-darwin-arm64       fakeloading-linux-arm64       fakeloading-windows-arm64.exe
```

**From source:**

```bash
git clone https://github.com/alfajrimutawadhi/fakeloading
cd fakeloading
make build          # binary at bin/fakeloading (bin/fakeloading.exe on Windows)
```

Or build all six platform targets at once with `make build-all`.

### Update

**With Go:** re-run the install command to pull the latest version:

```bash
go install github.com/alfajrimutawadhi/fakeloading@latest
```

**Prebuilt binaries:** re-download the latest binary for your OS/arch (same command as the install step above) and replace the old file.

**From source:**

```bash
git pull
make build          # bin/fakeloading (bin/fakeloading.exe on Windows)
```

### Uninstall

fakeloading is a single static binary — it writes no config, cache, or state files, so uninstalling means deleting one file:

**With Go** — remove it from your Go bin directory (`go env GOPATH`/`bin`):

```bash
# macOS / Linux
rm "$HOME/go/bin/fakeloading"
```

```powershell
# Windows
Remove-Item "$env:USERPROFILE\go\bin\fakeloading.exe"
```

**Prebuilt binaries** — delete the file wherever you placed it:

```bash
# macOS / Linux
sudo rm /usr/local/bin/fakeloading
```

```powershell
# Windows
Remove-Item "$env:USERPROFILE\bin\fakeloading.exe"
```

**From source** — delete the built binary, or wipe the whole build output:

```bash
rm bin/fakeloading          # or: make clean  (removes bin/)
```

```powershell
# Windows
Remove-Item bin\fakeloading.exe   # or: make clean  (removes bin\)
```

## Usage

```bash
fakeloading                          # infinite until Ctrl+C
fakeloading --duration=1h            # runs for 1 hour, then exits with a summary
fakeloading -d 1h30m -b 5 -s fast    # 90 minutes, five bars, fast logs
fakeloading --quiet --no-color       # log lines only, plain text
```

Stop early any time with `Ctrl+C` or `q`.

### Flags

| Flag | Description |
|------|-------------|
| `-d, --duration <dur>` | Run for a fixed duration then exit. Omit, `0` or `inf` = infinite |
| `-s, --speed <speed>`  | Log & task speed: `slow` \| `normal` \| `fast` \| `turbo` (default `normal`) |
| `-b, --bars <n>`       | Number of progress bars, 0–5 (default 3) |
| `--no-color`           | Disable colored output |
| `-q, --quiet`          | Hide header, bars and footer; log lines only |
| `-v, --version`        | Print version |
| `-h, --help`           | Show help |

### Duration syntax

Human-friendly units, combinable: `d`, `h`, `m`, `s`.

```bash
fakeloading --duration=90s      # 1 minute 30
fakeloading --duration=45m      # 45 minutes
fakeloading --duration=1h30m    # 90 minutes
fakeloading --duration=1d12h    # 36 hours
fakeloading --duration=0        # infinite (same as omitting the flag)
```

### Speed profiles

| Speed    | Log rate        | Task speed |
|----------|-----------------|------------|
| `slow`   | ~1 line / 2.2s  | 0.5×       |
| `normal` | ~1 line / 1.1s  | 1×         |
| `fast`   | ~2 lines / s    | 2×         |
| `turbo`  | ~7 lines / s    | 4×         |

## What it prints

Log lines are assembled from templates with weighted vocabulary, so output reads naturally but never repeats the same way twice:

- `Streaming completion … 3,120 tokens (64 tok/s)`
- `Embedding 512 chunks → vector store qdrant`
- `Agent step 3: search("llm latency p99")`
- `GPU H100 util 72% · VRAM 141 GB · 75°C`
- `Fine-tune epoch 12 · loss 0.741 · lr 2e-5`
- `Upstream 502 · failing over to eu-west-2`
- `Loading model weights llama-3.1-70b — done in 11.7s (1 retries)`

When the duration expires (or you stop it), fakeloading restores your terminal and prints a final summary on top of it:

```
✔ run completed — 01:00:00 elapsed · 138 tasks done · 42,318 tokens streamed · 2 retries
```

## Screenshots

Generate a terminal recording with [vhs](https://github.com/charmbracelet/vhs):

```bash
vhs < docs/demo.tape
```

## Development

```bash
make build       # build ./bin/fakeloading (./bin/fakeloading.exe on Windows)
make test        # run unit tests
make vet         # go vet
make build-all   # cross-compile all 6 platform targets
make clean       # remove bin/
```

On Windows the Makefile works with GNU make (e.g. `choco install make`); the
native binary is produced as `bin/fakeloading.exe`.

Project layout:

```
main.go                  flags, validation, program bootstrap
internal/duration.go     human duration parsing ("1h30m", "2d12h") + clock formatting
internal/generator.go    AI-themed log engine: templates + slot filling, weighted levels
internal/tasks.go        fake task lifecycle (spawn → progress → done/retry)
internal/model.go        bubbletea model: ticks, engine, rendering
internal/messages.go     tea.Msg types + tick scheduler
internal/styles.go       lipgloss styles (color / no-color)
```

## License

[MIT](LICENSE)
