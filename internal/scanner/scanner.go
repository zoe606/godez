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
