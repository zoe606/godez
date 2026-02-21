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
