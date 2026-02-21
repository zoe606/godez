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
