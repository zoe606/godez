# Godez Port Manager — Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build an interactive TUI port manager that lists listening ports grouped by app type, supports fuzzy search, and lets you kill processes with one keystroke.

**Architecture:** Three layers — Scanner (lsof parser), Classifier (group assignment), TUI (bubbletea). Data flows: Scanner → Classifier → TUI. All business logic is in pure, testable functions separate from the TUI.

**Tech Stack:** Go, bubbletea (TUI), lipgloss (styling), bubbles (text input), sahilm/fuzzy (search)

**Design note:** The original design had `k` mapped to both vim-up navigation and kill. This plan resolves the conflict: `j/k` for navigation, `enter` or `x` for kill.

---

### Task 1: Project Scaffold & Dependencies

**Files:**
- Create: `go.mod`
- Create: `internal/types/types.go`
- Create: `main.go` (placeholder)

**Step 1: Initialize Go module**

Run:
```bash
cd /Users/librantara.erlangga/dev/personal/godez && go mod init godez
```
Expected: `go.mod` created

**Step 2: Install dependencies**

Run:
```bash
cd /Users/librantara.erlangga/dev/personal/godez && go get github.com/charmbracelet/bubbletea github.com/charmbracelet/lipgloss github.com/charmbracelet/bubbles github.com/sahilm/fuzzy
```
Expected: `go.sum` created, deps downloaded

**Step 3: Create directory structure**

Run:
```bash
mkdir -p /Users/librantara.erlangga/dev/personal/godez/internal/{types,scanner,classifier,search,process,tui}
```

**Step 4: Create shared types**

Create `internal/types/types.go`:
```go
package types

type PortEntry struct {
	Port    int
	PID     int
	Command string
	Group   string
	Uptime  string
}

type Group struct {
	Name    string
	Entries []PortEntry
}
```

**Step 5: Create placeholder main.go**

Create `main.go`:
```go
package main

import "fmt"

func main() {
	fmt.Println("godez — interactive port manager")
}
```

**Step 6: Verify build**

Run:
```bash
cd /Users/librantara.erlangga/dev/personal/godez && go build -o godez . && ./godez
```
Expected: prints "godez — interactive port manager"

**Step 7: Commit**

```bash
cd /Users/librantara.erlangga/dev/personal/godez && git add go.mod go.sum main.go internal/types/types.go && git commit -m "scaffold: init go module with types and dependencies"
```

---

### Task 2: Scanner — lsof Parser (TDD)

**Files:**
- Create: `internal/scanner/scanner_test.go`
- Create: `internal/scanner/scanner.go`

**Step 1: Write the failing tests**

Create `internal/scanner/scanner_test.go`:
```go
package scanner

import (
	"testing"
)

func TestParseLsofOutput(t *testing.T) {
	input := "COMMAND     PID    USER   FD   TYPE             DEVICE SIZE/OFF NODE NAME\n" +
		"node      12345   user   23u  IPv6 0x1234567890      0t0  TCP *:5173 (LISTEN)\n" +
		"php       9800    user   10u  IPv4 0x0987654321      0t0  TCP 127.0.0.1:8000 (LISTEN)"

	entries := ParseLsofOutput(input)

	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}

	if entries[0].Port != 5173 {
		t.Errorf("expected port 5173, got %d", entries[0].Port)
	}
	if entries[0].PID != 12345 {
		t.Errorf("expected PID 12345, got %d", entries[0].PID)
	}
	if entries[0].Command != "node" {
		t.Errorf("expected command 'node', got '%s'", entries[0].Command)
	}

	if entries[1].Port != 8000 {
		t.Errorf("expected port 8000, got %d", entries[1].Port)
	}
	if entries[1].PID != 9800 {
		t.Errorf("expected PID 9800, got %d", entries[1].PID)
	}
	if entries[1].Command != "php" {
		t.Errorf("expected command 'php', got '%s'", entries[1].Command)
	}
}

func TestParseLsofOutput_EmptyInput(t *testing.T) {
	entries := ParseLsofOutput("")
	if len(entries) != 0 {
		t.Fatalf("expected 0 entries, got %d", len(entries))
	}
}

func TestParseLsofOutput_HeaderOnly(t *testing.T) {
	input := "COMMAND     PID    USER   FD   TYPE             DEVICE SIZE/OFF NODE NAME"
	entries := ParseLsofOutput(input)
	if len(entries) != 0 {
		t.Fatalf("expected 0 entries, got %d", len(entries))
	}
}

func TestParseLsofOutput_SkipsMalformedLines(t *testing.T) {
	input := "COMMAND     PID    USER   FD   TYPE             DEVICE SIZE/OFF NODE NAME\n" +
		"this is malformed\n" +
		"node      12345   user   23u  IPv6 0x1234567890      0t0  TCP *:5173 (LISTEN)"

	entries := ParseLsofOutput(input)
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Port != 5173 {
		t.Errorf("expected port 5173, got %d", entries[0].Port)
	}
}

func TestParseLsofOutput_DeduplicatesByPIDPort(t *testing.T) {
	input := "COMMAND     PID    USER   FD   TYPE             DEVICE SIZE/OFF NODE NAME\n" +
		"node      12345   user   23u  IPv4 0x1234567890      0t0  TCP *:5173 (LISTEN)\n" +
		"node      12345   user   24u  IPv6 0x1234567891      0t0  TCP *:5173 (LISTEN)"

	entries := ParseLsofOutput(input)
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry after dedup, got %d", len(entries))
	}
}

func TestParseUptime(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"30", "<1m"},
		{"05:30", "5m"},
		{"02:05:30", "2h 5m"},
		{"1-02:05:30", "1d 2h"},
		{"   05:30   ", "5m"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := ParseUptime(tt.input)
			if result != tt.expected {
				t.Errorf("ParseUptime(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}
```

**Step 2: Run tests to verify they fail**

Run:
```bash
cd /Users/librantara.erlangga/dev/personal/godez && go test ./internal/scanner/ -v
```
Expected: FAIL — functions not defined

**Step 3: Implement the scanner**

Create `internal/scanner/scanner.go`:
```go
package scanner

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"godez/internal/types"
)

// ParseLsofOutput parses raw lsof output into PortEntry slices.
func ParseLsofOutput(output string) []types.PortEntry {
	var entries []types.PortEntry
	seen := make(map[string]bool)
	lines := strings.Split(output, "\n")

	for i, line := range lines {
		if i == 0 || strings.TrimSpace(line) == "" {
			continue
		}

		entry, ok := parseLine(line)
		if !ok {
			continue
		}

		key := fmt.Sprintf("%d:%d", entry.PID, entry.Port)
		if seen[key] {
			continue
		}
		seen[key] = true
		entries = append(entries, entry)
	}

	return entries
}

func parseLine(line string) (types.PortEntry, bool) {
	fields := strings.Fields(line)
	if len(fields) < 9 {
		return types.PortEntry{}, false
	}

	command := fields[0]
	pid, err := strconv.Atoi(fields[1])
	if err != nil {
		return types.PortEntry{}, false
	}

	name := fields[8]
	colonIdx := strings.LastIndex(name, ":")
	if colonIdx == -1 {
		return types.PortEntry{}, false
	}

	portStr := name[colonIdx+1:]
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return types.PortEntry{}, false
	}

	return types.PortEntry{
		Port:    port,
		PID:     pid,
		Command: command,
	}, true
}

// ParseUptime converts ps etime format to human-readable string.
func ParseUptime(etime string) string {
	etime = strings.TrimSpace(etime)
	var days, hours, minutes int

	if strings.Contains(etime, "-") {
		parts := strings.SplitN(etime, "-", 2)
		days, _ = strconv.Atoi(parts[0])
		etime = parts[1]
	}

	parts := strings.Split(etime, ":")
	switch len(parts) {
	case 3:
		hours, _ = strconv.Atoi(parts[0])
		minutes, _ = strconv.Atoi(parts[1])
	case 2:
		minutes, _ = strconv.Atoi(parts[0])
	default:
		return "<1m"
	}

	if days > 0 {
		return fmt.Sprintf("%dd %dh", days, hours)
	}
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, minutes)
	}
	return fmt.Sprintf("%dm", minutes)
}

// Scan runs lsof and returns enriched port entries.
func Scan() ([]types.PortEntry, error) {
	out, err := exec.Command("lsof", "-iTCP", "-sTCP:LISTEN", "-nP").Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			return nil, nil // no listening ports
		}
		return nil, fmt.Errorf("lsof: %w", err)
	}

	entries := ParseLsofOutput(string(out))

	for i := range entries {
		entries[i].Command = getFullCommand(entries[i].PID)
		entries[i].Uptime = getUptime(entries[i].PID)
	}

	return entries, nil
}

func getFullCommand(pid int) string {
	out, err := exec.Command("ps", "-o", "command=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return "unknown"
	}
	cmd := strings.TrimSpace(string(out))
	if cmd == "" {
		return "unknown"
	}
	return cmd
}

func getUptime(pid int) string {
	out, err := exec.Command("ps", "-o", "etime=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return "?"
	}
	return ParseUptime(string(out))
}
```

**Step 4: Run tests to verify they pass**

Run:
```bash
cd /Users/librantara.erlangga/dev/personal/godez && go test ./internal/scanner/ -v
```
Expected: all PASS

**Step 5: Commit**

```bash
cd /Users/librantara.erlangga/dev/personal/godez && git add internal/scanner/ && git commit -m "feat: add lsof parser and uptime parser with tests"
```

---

### Task 3: Classifier (TDD)

**Files:**
- Create: `internal/classifier/classifier_test.go`
- Create: `internal/classifier/classifier.go`

**Step 1: Write the failing tests**

Create `internal/classifier/classifier_test.go`:
```go
package classifier

import (
	"testing"

	"godez/internal/types"
)

func TestClassify(t *testing.T) {
	tests := []struct {
		command  string
		expected string
	}{
		{"node /app/node_modules/.bin/vite dev", "Vite"},
		{"node vite preview", "Vite"},
		{"/usr/local/bin/node server.js", "Node"},
		{"node index.js", "Node"},
		{"php artisan serve", "PHP"},
		{"php-fpm", "PHP"},
		{"go run main.go", "Go"},
		{"/usr/local/bin/go run .", "Go"},
		{"python manage.py runserver", "Python"},
		{"uvicorn main:app", "Python"},
		{"gunicorn app:app", "Python"},
		{"nginx: master process", "Other"},
		{"unknown-binary", "Other"},
	}

	for _, tt := range tests {
		t.Run(tt.command, func(t *testing.T) {
			result := Classify(tt.command)
			if result != tt.expected {
				t.Errorf("Classify(%q) = %q, want %q", tt.command, result, tt.expected)
			}
		})
	}
}

func TestGroupEntries(t *testing.T) {
	entries := []types.PortEntry{
		{Port: 5173, PID: 1, Command: "node vite dev", Group: "Vite"},
		{Port: 5174, PID: 2, Command: "node vite dev", Group: "Vite"},
		{Port: 3000, PID: 3, Command: "node server.js", Group: "Node"},
		{Port: 8000, PID: 4, Command: "php artisan serve", Group: "PHP"},
		{Port: 5175, PID: 5, Command: "node vite preview", Group: "Vite"},
	}

	groups := GroupEntries(entries)

	if len(groups) != 3 {
		t.Fatalf("expected 3 groups, got %d", len(groups))
	}

	// Sorted by count descending: Vite(3), Node(1), PHP(1)
	if groups[0].Name != "Vite" {
		t.Errorf("expected first group 'Vite', got '%s'", groups[0].Name)
	}
	if len(groups[0].Entries) != 3 {
		t.Errorf("expected 3 Vite entries, got %d", len(groups[0].Entries))
	}
}

func TestGroupEntries_Empty(t *testing.T) {
	groups := GroupEntries(nil)
	if len(groups) != 0 {
		t.Fatalf("expected 0 groups, got %d", len(groups))
	}
}
```

**Step 2: Run tests to verify they fail**

Run:
```bash
cd /Users/librantara.erlangga/dev/personal/godez && go test ./internal/classifier/ -v
```
Expected: FAIL — functions not defined

**Step 3: Implement the classifier**

Create `internal/classifier/classifier.go`:
```go
package classifier

import (
	"sort"
	"strings"

	"godez/internal/types"
)

type rule struct {
	name    string
	matcher func(cmd string) bool
}

var rules = []rule{
	{"Vite", func(cmd string) bool { return strings.Contains(strings.ToLower(cmd), "vite") }},
	{"Node", func(cmd string) bool {
		lower := strings.ToLower(cmd)
		return strings.HasPrefix(lower, "node") || strings.Contains(lower, "/node ")
	}},
	{"PHP", func(cmd string) bool {
		lower := strings.ToLower(cmd)
		return strings.HasPrefix(lower, "php") || strings.Contains(lower, "/php")
	}},
	{"Go", func(cmd string) bool {
		lower := strings.ToLower(cmd)
		return strings.HasPrefix(lower, "go run") || strings.Contains(lower, "/go run")
	}},
	{"Python", func(cmd string) bool {
		lower := strings.ToLower(cmd)
		return strings.HasPrefix(lower, "python") || strings.Contains(lower, "/python") ||
			strings.HasPrefix(lower, "uvicorn") || strings.HasPrefix(lower, "gunicorn")
	}},
}

// Classify returns the group name for a command string.
func Classify(command string) string {
	for _, r := range rules {
		if r.matcher(command) {
			return r.name
		}
	}
	return "Other"
}

// ClassifyEntries sets the Group field on each entry.
func ClassifyEntries(entries []types.PortEntry) {
	for i := range entries {
		entries[i].Group = Classify(entries[i].Command)
	}
}

// GroupEntries organizes entries into groups sorted by count (descending).
func GroupEntries(entries []types.PortEntry) []types.Group {
	if len(entries) == 0 {
		return nil
	}

	groupMap := make(map[string][]types.PortEntry)
	for _, e := range entries {
		groupMap[e.Group] = append(groupMap[e.Group], e)
	}

	groups := make([]types.Group, 0, len(groupMap))
	for name, ents := range groupMap {
		groups = append(groups, types.Group{Name: name, Entries: ents})
	}

	sort.Slice(groups, func(i, j int) bool {
		if len(groups[i].Entries) != len(groups[j].Entries) {
			return len(groups[i].Entries) > len(groups[j].Entries)
		}
		return groups[i].Name < groups[j].Name
	})

	return groups
}
```

**Step 4: Run tests to verify they pass**

Run:
```bash
cd /Users/librantara.erlangga/dev/personal/godez && go test ./internal/classifier/ -v
```
Expected: all PASS

**Step 5: Commit**

```bash
cd /Users/librantara.erlangga/dev/personal/godez && git add internal/classifier/ && git commit -m "feat: add process classifier with group rules and tests"
```

---

### Task 4: Fuzzy Search (TDD)

**Files:**
- Create: `internal/search/search_test.go`
- Create: `internal/search/search.go`

**Step 1: Write the failing tests**

Create `internal/search/search_test.go`:
```go
package search

import (
	"testing"

	"godez/internal/types"
)

func makeEntries() []types.PortEntry {
	return []types.PortEntry{
		{Port: 5173, PID: 12345, Command: "node vite dev", Group: "Vite"},
		{Port: 5174, PID: 12346, Command: "node vite dev", Group: "Vite"},
		{Port: 3000, PID: 11200, Command: "node server.js", Group: "Node"},
		{Port: 8000, PID: 9800, Command: "php artisan serve", Group: "PHP"},
	}
}

func TestFilter_EmptyQuery(t *testing.T) {
	entries := makeEntries()
	result := Filter(entries, "")
	if len(result) != len(entries) {
		t.Errorf("empty query should return all entries, got %d", len(result))
	}
}

func TestFilter_ByPort(t *testing.T) {
	entries := makeEntries()
	result := Filter(entries, "5173")
	if len(result) != 1 {
		t.Fatalf("expected 1 match for '5173', got %d", len(result))
	}
	if result[0].Port != 5173 {
		t.Errorf("expected port 5173, got %d", result[0].Port)
	}
}

func TestFilter_ByCommand(t *testing.T) {
	entries := makeEntries()
	result := Filter(entries, "vit")
	if len(result) != 2 {
		t.Fatalf("expected 2 matches for 'vit', got %d", len(result))
	}
}

func TestFilter_ByGroup(t *testing.T) {
	entries := makeEntries()
	result := Filter(entries, "PHP")
	if len(result) != 1 {
		t.Fatalf("expected 1 match for 'PHP', got %d", len(result))
	}
	if result[0].Group != "PHP" {
		t.Errorf("expected group PHP, got %s", result[0].Group)
	}
}

func TestFilter_NoMatch(t *testing.T) {
	entries := makeEntries()
	result := Filter(entries, "zzzzz")
	if len(result) != 0 {
		t.Errorf("expected 0 matches for 'zzzzz', got %d", len(result))
	}
}

func TestFilter_EmptyEntries(t *testing.T) {
	result := Filter(nil, "test")
	if len(result) != 0 {
		t.Errorf("expected 0 matches for nil entries, got %d", len(result))
	}
}
```

**Step 2: Run tests to verify they fail**

Run:
```bash
cd /Users/librantara.erlangga/dev/personal/godez && go test ./internal/search/ -v
```
Expected: FAIL — function not defined

**Step 3: Implement fuzzy search**

Create `internal/search/search.go`:
```go
package search

import (
	"fmt"

	"github.com/sahilm/fuzzy"
	"godez/internal/types"
)

// Filter returns entries matching the query using fuzzy search.
func Filter(entries []types.PortEntry, query string) []types.PortEntry {
	if query == "" {
		return entries
	}
	if len(entries) == 0 {
		return nil
	}

	strs := make([]string, len(entries))
	for i, e := range entries {
		strs[i] = fmt.Sprintf("%d %d %s %s", e.Port, e.PID, e.Command, e.Group)
	}

	matches := fuzzy.Find(query, strs)
	result := make([]types.PortEntry, len(matches))
	for i, m := range matches {
		result[i] = entries[m.Index]
	}
	return result
}
```

**Step 4: Run tests to verify they pass**

Run:
```bash
cd /Users/librantara.erlangga/dev/personal/godez && go test ./internal/search/ -v
```
Expected: all PASS

**Step 5: Commit**

```bash
cd /Users/librantara.erlangga/dev/personal/godez && git add internal/search/ && git commit -m "feat: add fuzzy search filter with tests"
```

---

### Task 5: Process Killer (TDD)

**Files:**
- Create: `internal/process/process_test.go`
- Create: `internal/process/process.go`

**Step 1: Write the failing tests**

Create `internal/process/process_test.go`:
```go
package process

import (
	"errors"
	"syscall"
	"testing"
)

type mockProcess struct {
	signalsSent []syscall.Signal
	signalErr   error
	alive       bool
}

func (m *mockProcess) Signal(sig syscall.Signal) error {
	m.signalsSent = append(m.signalsSent, sig)
	return m.signalErr
}

func TestKill_SendsSIGTERM(t *testing.T) {
	mock := &mockProcess{alive: true}
	finder := func(pid int) (Process, error) { return mock, nil }

	err := Kill(1234, finder)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.signalsSent) == 0 {
		t.Fatal("expected at least one signal sent")
	}
	if mock.signalsSent[0] != syscall.SIGTERM {
		t.Errorf("expected SIGTERM, got %v", mock.signalsSent[0])
	}
}

func TestKill_ProcessNotFound(t *testing.T) {
	finder := func(pid int) (Process, error) {
		return nil, errors.New("no such process")
	}

	err := Kill(1234, finder)
	if err == nil {
		t.Fatal("expected error for missing process")
	}
}

func TestKill_PermissionDenied(t *testing.T) {
	mock := &mockProcess{signalErr: syscall.EPERM}
	finder := func(pid int) (Process, error) { return mock, nil }

	err := Kill(1234, finder)
	if err == nil {
		t.Fatal("expected permission denied error")
	}
}

func TestForceKill_SendsSIGKILL(t *testing.T) {
	mock := &mockProcess{alive: true}
	finder := func(pid int) (Process, error) { return mock, nil }

	err := ForceKill(1234, finder)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(mock.signalsSent) == 0 {
		t.Fatal("expected SIGKILL sent")
	}
	if mock.signalsSent[0] != syscall.SIGKILL {
		t.Errorf("expected SIGKILL, got %v", mock.signalsSent[0])
	}
}
```

**Step 2: Run tests to verify they fail**

Run:
```bash
cd /Users/librantara.erlangga/dev/personal/godez && go test ./internal/process/ -v
```
Expected: FAIL — types/functions not defined

**Step 3: Implement the killer**

Create `internal/process/process.go`:
```go
package process

import (
	"fmt"
	"os"
	"syscall"
)

// Process abstracts signal sending for testability.
type Process interface {
	Signal(sig syscall.Signal) error
}

// ProcessFinder locates a process by PID.
type ProcessFinder func(pid int) (Process, error)

// osProcess wraps os.Process to implement our Process interface.
type osProcess struct {
	proc *os.Process
}

func (p *osProcess) Signal(sig syscall.Signal) error {
	return p.proc.Signal(sig)
}

// FindOSProcess is the real ProcessFinder using os.FindProcess.
func FindOSProcess(pid int) (Process, error) {
	proc, err := os.FindProcess(pid)
	if err != nil {
		return nil, fmt.Errorf("find process %d: %w", pid, err)
	}
	return &osProcess{proc: proc}, nil
}

// Kill sends SIGTERM to the process.
func Kill(pid int, finder ProcessFinder) error {
	proc, err := finder(pid)
	if err != nil {
		return err
	}
	return proc.Signal(syscall.SIGTERM)
}

// ForceKill sends SIGKILL to the process.
func ForceKill(pid int, finder ProcessFinder) error {
	proc, err := finder(pid)
	if err != nil {
		return err
	}
	return proc.Signal(syscall.SIGKILL)
}
```

**Step 4: Run tests to verify they pass**

Run:
```bash
cd /Users/librantara.erlangga/dev/personal/godez && go test ./internal/process/ -v
```
Expected: all PASS

**Step 5: Commit**

```bash
cd /Users/librantara.erlangga/dev/personal/godez && git add internal/process/ && git commit -m "feat: add process killer with SIGTERM/SIGKILL and tests"
```

---

### Task 6: TUI — Styles & Key Bindings

**Files:**
- Create: `internal/tui/styles.go`
- Create: `internal/tui/keys.go`

**Step 1: Create styles**

Create `internal/tui/styles.go`:
```go
package tui

import "github.com/charmbracelet/lipgloss"

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#FAFAFA")).
			Background(lipgloss.Color("#7D56F4")).
			Padding(0, 1)

	groupHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#7D56F4"))

	columnHeaderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("241")).
				Bold(true)

	selectedRowStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#FAFAFA")).
				Background(lipgloss.Color("#7D56F4"))

	normalRowStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	cursorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#7D56F4")).
			Bold(true)

	footerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF0000")).
			Bold(true)

	confirmStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFD700")).
			Bold(true)

	emptyStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Italic(true)
)
```

**Step 2: Create key bindings**

Create `internal/tui/keys.go`:
```go
package tui

import "github.com/charmbracelet/bubbletea"

func isQuit(msg tea.KeyMsg) bool {
	return msg.String() == "q" || msg.String() == "ctrl+c"
}

func isUp(msg tea.KeyMsg) bool {
	return msg.String() == "up" || msg.String() == "k"
}

func isDown(msg tea.KeyMsg) bool {
	return msg.String() == "down" || msg.String() == "j"
}

func isKill(msg tea.KeyMsg) bool {
	return msg.String() == "x" || msg.String() == "enter"
}

func isSearch(msg tea.KeyMsg) bool {
	return msg.String() == "/"
}

func isRefresh(msg tea.KeyMsg) bool {
	return msg.String() == "r"
}

func isEscape(msg tea.KeyMsg) bool {
	return msg.String() == "esc"
}

func isConfirmYes(msg tea.KeyMsg) bool {
	return msg.String() == "y"
}

func isConfirmNo(msg tea.KeyMsg) bool {
	return msg.String() == "n" || msg.String() == "esc"
}
```

**Step 3: Verify build**

Run:
```bash
cd /Users/librantara.erlangga/dev/personal/godez && go build ./internal/tui/
```
Expected: builds without error

**Step 4: Commit**

```bash
cd /Users/librantara.erlangga/dev/personal/godez && git add internal/tui/styles.go internal/tui/keys.go && git commit -m "feat: add TUI styles and key bindings"
```

---

### Task 7: TUI — Model, Update & View

**Files:**
- Create: `internal/tui/model.go`

This is the main TUI logic. The model manages three modes: normal navigation, search input, and kill confirmation.

**Step 1: Create the TUI model**

Create `internal/tui/model.go`:
```go
package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"godez/internal/classifier"
	"godez/internal/process"
	"godez/internal/scanner"
	"godez/internal/search"
	"godez/internal/types"
)

type mode int

const (
	modeNormal mode = iota
	modeSearch
	modeConfirm
)

type Model struct {
	entries    []types.PortEntry
	groups     []types.Group
	flatRows   []types.PortEntry // flattened view for cursor navigation
	cursor     int
	mode       mode
	searchInput textinput.Model
	message    string
	err        string
	width      int
	height     int
}

type scanResultMsg struct {
	entries []types.PortEntry
	err     error
}

func doScan() tea.Msg {
	entries, err := scanner.Scan()
	return scanResultMsg{entries: entries, err: err}
}

func New() Model {
	ti := textinput.New()
	ti.Placeholder = "type to search..."
	ti.CharLimit = 50
	ti.Width = 30

	return Model{
		searchInput: ti,
		mode:        modeNormal,
	}
}

func (m Model) Init() tea.Cmd {
	return doScan
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case scanResultMsg:
		if msg.err != nil {
			m.err = msg.err.Error()
			return m, nil
		}
		m.err = ""
		m.entries = msg.entries
		classifier.ClassifyEntries(m.entries)
		m.applyFilter()
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	if m.mode == modeSearch {
		var cmd tea.Cmd
		m.searchInput, cmd = m.searchInput.Update(msg)
		m.applyFilter()
		return m, cmd
	}

	return m, nil
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.mode {
	case modeConfirm:
		return m.handleConfirmKey(msg)
	case modeSearch:
		return m.handleSearchKey(msg)
	default:
		return m.handleNormalKey(msg)
	}
}

func (m *Model) handleNormalKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case isQuit(msg):
		return m, tea.Quit
	case isUp(msg):
		if m.cursor > 0 {
			m.cursor--
		}
	case isDown(msg):
		if m.cursor < len(m.flatRows)-1 {
			m.cursor++
		}
	case isKill(msg):
		if len(m.flatRows) > 0 {
			m.mode = modeConfirm
			m.message = ""
		}
	case isSearch(msg):
		m.mode = modeSearch
		m.searchInput.Focus()
		return m, textinput.Blink
	case isRefresh(msg):
		m.message = ""
		m.err = ""
		return m, doScan
	}
	return m, nil
}

func (m *Model) handleSearchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case isEscape(msg):
		m.mode = modeNormal
		m.searchInput.SetValue("")
		m.searchInput.Blur()
		m.applyFilter()
		return m, nil
	case msg.String() == "enter":
		m.mode = modeNormal
		m.searchInput.Blur()
		return m, nil
	}

	var cmd tea.Cmd
	m.searchInput, cmd = m.searchInput.Update(msg)
	m.applyFilter()
	return m, cmd
}

func (m *Model) handleConfirmKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if isConfirmYes(msg) {
		entry := m.flatRows[m.cursor]
		err := process.Kill(entry.PID, process.FindOSProcess)
		if err != nil {
			m.err = fmt.Sprintf("kill %d: %s (try sudo)", entry.PID, err)
		} else {
			m.message = fmt.Sprintf("killed %d (%s) on port %d", entry.PID, entry.Command, entry.Port)
		}
		m.mode = modeNormal
		return m, doScan
	}
	m.mode = modeNormal
	return m, nil
}

func (m *Model) applyFilter() {
	query := m.searchInput.Value()
	filtered := search.Filter(m.entries, query)
	classifier.ClassifyEntries(filtered)
	m.groups = classifier.GroupEntries(filtered)

	m.flatRows = nil
	for _, g := range m.groups {
		m.flatRows = append(m.flatRows, g.Entries...)
	}

	if m.cursor >= len(m.flatRows) {
		m.cursor = max(0, len(m.flatRows)-1)
	}
}

func (m Model) View() string {
	var b strings.Builder

	// Title bar
	title := titleStyle.Render(" godez ")
	b.WriteString(title)
	b.WriteString("\n\n")

	// Search bar
	if m.mode == modeSearch {
		b.WriteString("  Search: ")
		b.WriteString(m.searchInput.View())
	} else if m.searchInput.Value() != "" {
		b.WriteString(fmt.Sprintf("  Search: %s", m.searchInput.Value()))
	}
	b.WriteString("\n\n")

	// Error message
	if m.err != "" {
		b.WriteString("  ")
		b.WriteString(errorStyle.Render(m.err))
		b.WriteString("\n\n")
	}

	// Success message
	if m.message != "" {
		b.WriteString(fmt.Sprintf("  %s\n\n", m.message))
	}

	// Empty state
	if len(m.flatRows) == 0 {
		b.WriteString("  ")
		b.WriteString(emptyStyle.Render("No listening ports found."))
		b.WriteString("\n")
	}

	// Groups
	rowIdx := 0
	for _, g := range m.groups {
		header := fmt.Sprintf("── %s (%d) ", g.Name, len(g.Entries))
		padding := strings.Repeat("─", max(0, 50-len(header)))
		b.WriteString("  ")
		b.WriteString(groupHeaderStyle.Render(header + padding))
		b.WriteString("\n")

		// Column headers
		b.WriteString("  ")
		b.WriteString(columnHeaderStyle.Render(
			fmt.Sprintf("  %-8s %-8s %-30s %s", "PORT", "PID", "COMMAND", "UPTIME"),
		))
		b.WriteString("\n")

		for _, entry := range g.Entries {
			cursor := "  "
			if rowIdx == m.cursor {
				cursor = cursorStyle.Render("▸ ")
			}

			line := fmt.Sprintf("%-8d %-8d %-30s %s",
				entry.Port, entry.PID, truncate(entry.Command, 30), entry.Uptime)

			if rowIdx == m.cursor {
				b.WriteString(cursor + selectedRowStyle.Render(line))
			} else {
				b.WriteString(cursor + normalRowStyle.Render(line))
			}
			b.WriteString("\n")
			rowIdx++
		}
		b.WriteString("\n")
	}

	// Confirmation prompt
	if m.mode == modeConfirm && len(m.flatRows) > 0 {
		entry := m.flatRows[m.cursor]
		prompt := fmt.Sprintf("  Kill process %d (%s) on port %d? [y/N] ",
			entry.PID, truncate(entry.Command, 20), entry.Port)
		b.WriteString(confirmStyle.Render(prompt))
		b.WriteString("\n")
	}

	// Footer
	b.WriteString("\n")
	var footer string
	switch m.mode {
	case modeSearch:
		footer = "  [enter] apply  [esc] clear"
	case modeConfirm:
		footer = "  [y] confirm  [n/esc] cancel"
	default:
		footer = "  [/] search  [x/enter] kill  [r] refresh  [q] quit"
	}
	b.WriteString(footerStyle.Render(footer))
	b.WriteString("\n")

	return b.String()
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-1] + "…"
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
```

**Step 2: Verify build**

Run:
```bash
cd /Users/librantara.erlangga/dev/personal/godez && go build ./internal/tui/
```
Expected: builds without error

**Step 3: Commit**

```bash
cd /Users/librantara.erlangga/dev/personal/godez && git add internal/tui/model.go && git commit -m "feat: add TUI model with navigation, search, and kill confirmation"
```

---

### Task 8: Main Entry Point & Integration

**Files:**
- Modify: `main.go`

**Step 1: Wire up main.go**

Replace `main.go` with:
```go
package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"godez/internal/tui"
)

func main() {
	p := tea.NewProgram(tui.New(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
```

**Step 2: Build and test manually**

Run:
```bash
cd /Users/librantara.erlangga/dev/personal/godez && go build -o godez . && ./godez
```
Expected: TUI launches, shows listening ports grouped by type. Test:
- `j/k` navigate up/down
- `/` opens search, type a query, `esc` clears
- `x` or `enter` on a row shows kill confirmation
- `r` refreshes
- `q` quits

**Step 3: Run all tests**

Run:
```bash
cd /Users/librantara.erlangga/dev/personal/godez && go test ./... -v
```
Expected: all tests pass

**Step 4: Commit**

```bash
cd /Users/librantara.erlangga/dev/personal/godez && git add main.go && git commit -m "feat: wire up main entry point with bubbletea TUI"
```

**Step 5: Final integration test — run against live system**

Run:
```bash
cd /Users/librantara.erlangga/dev/personal/godez && go test ./... -v -count=1
```
Expected: all PASS, no panics

**Step 6: Final commit with all files**

```bash
cd /Users/librantara.erlangga/dev/personal/godez && git add -A && git status
```
If any unstaged files, commit:
```bash
git commit -m "chore: ensure all files committed"
```
