package search

import (
	"fmt"

	"github.com/sahilm/fuzzy"
	"godez/internal/types"
)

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
	if len(matches) == 0 {
		return nil
	}

	// Filter out low-quality matches. fuzzy.Find returns results sorted by
	// score (highest first). When the best score is positive we drop any
	// match whose score falls below half the best score; this avoids false
	// positives like "5174" matching the query "5173".
	best := matches[0].Score
	var filtered []fuzzy.Match
	for _, m := range matches {
		if best <= 0 || m.Score*2 >= best {
			filtered = append(filtered, m)
		}
	}

	result := make([]types.PortEntry, len(filtered))
	for i, m := range filtered {
		result[i] = entries[m.Index]
	}
	return result
}
