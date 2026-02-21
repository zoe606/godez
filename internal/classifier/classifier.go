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

func Classify(command string) string {
	for _, r := range rules {
		if r.matcher(command) {
			return r.name
		}
	}
	return "Other"
}

func ClassifyEntries(entries []types.PortEntry) {
	for i := range entries {
		entries[i].Group = Classify(entries[i].Command)
	}
}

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
