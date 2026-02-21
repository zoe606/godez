# Godez — Interactive Port Manager

## Overview

A Go CLI/TUI tool for viewing active listening ports, searching/filtering them, and killing processes. Built with Bubbletea for a rich terminal experience.

## Problem

Managing multiple dev servers (Vite, Node, PHP, etc.) means ports pile up. Killing them requires remembering `lsof` and `kill` syntax. Godez makes this a one-keystroke operation.

## Architecture

Three layers, data flows one direction: Scanner → Classifier → TUI.

- **Scanner** — wraps `lsof -iTCP -sTCP:LISTEN -nP` to discover listening ports and processes. Reads process uptime via `ps -o etime=`.
- **Classifier** — assigns each process to a group (Vite, Node, PHP, Go, Python, Other) by inspecting the command string. First match wins, checked top-down.
- **TUI** — Bubbletea app with table view, fuzzy search, and kill confirmation.

## Data Model

```go
type PortEntry struct {
    Port    int
    PID     int
    Command string
    Group   string
    Uptime  string
}
```

## TUI Layout

```
┌─ godez ──────────────────────────────────────────────────┐
│ Search: _                                      [r]efresh │
│                                                          │
│ ── Vite (3) ──────────────────────────────────────────── │
│   PORT    PID     COMMAND              UPTIME            │
│ ▸ 5173    12345   node vite dev        2h 15m            │
│   5174    12346   node vite dev        1h 03m            │
│   5175    12400   node vite preview    10m               │
│                                                          │
│ ── Node (1) ─────────────────────────────────────────── │
│   3000    11200   node server.js       5h 22m            │
│                                                          │
│ [/] search  [k] kill  [r] refresh  [q] quit             │
└──────────────────────────────────────────────────────────┘
```

## Key Bindings

| Key | Action |
|-----|--------|
| `/` | Focus search input |
| `j/k` or `↑/↓` | Navigate rows |
| `k` | Kill selected process (with confirmation) |
| `r` | Refresh port list |
| `q` / `ctrl+c` | Quit |

## Search

Fuzzy search (using `sahilm/fuzzy`) matching against all columns: port, PID, command, group name. Typing `vit` matches Vite processes, `51` matches port 5173, etc.

## Kill Flow

1. User presses `k` on a selected row
2. Confirmation prompt: `Kill process <PID> (<command>) on port <port>? [y/N]`
3. Sends SIGTERM
4. If process still alive after 2 seconds, offers SIGKILL

## Classification Rules

| Group | Detection |
|-------|-----------|
| Vite | Command contains `vite` |
| Node | Command starts with `node` (not already Vite) |
| PHP | Command starts with `php` |
| Go | Command starts with `go run` or known Go binary |
| Python | Command starts with `python`, `uvicorn`, or `gunicorn` |
| Other | Everything else |

Groups sorted by count (most entries first). Empty groups hidden.

## Error Handling

- No listening ports → "No listening ports found" message
- Kill fails (permission denied) → inline error, suggest `sudo`
- Malformed lsof lines → skip silently

## Project Structure

```
godez/
├── main.go
├── go.mod
├── go.sum
├── internal/
│   ├── scanner/
│   │   ├── scanner.go
│   │   └── scanner_test.go
│   ├── classifier/
│   │   ├── classifier.go
│   │   └── classifier_test.go
│   ├── search/
│   │   ├── search.go
│   │   └── search_test.go
│   ├── process/
│   │   ├── process.go
│   │   └── process_test.go
│   └── tui/
│       ├── model.go
│       ├── keys.go
│       └── styles.go
└── docs/
    └── plans/
```

## Dependencies

- `github.com/charmbracelet/bubbletea` — TUI framework
- `github.com/charmbracelet/lipgloss` — styling
- `github.com/charmbracelet/bubbles` — table, text input components
- `github.com/sahilm/fuzzy` — fuzzy matching

## Testing

| Layer | What | Approach |
|-------|------|----------|
| Scanner/Parser | lsof output parsing | Sample output strings, assert field extraction |
| Classifier | Group assignment | Various commands, assert group labels |
| Fuzzy Search | Filter matching | Entries + query, assert matches |
| Kill logic | Signal flow | Mock os.Process, verify SIGTERM then SIGKILL |
| Integration | Live scanner | Run real lsof, verify no panics, valid structs |

No TUI tests — thin presentation layer over tested logic.
