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
