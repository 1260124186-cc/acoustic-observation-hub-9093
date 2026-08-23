package alert

import (
	"fmt"
	"strings"

	"example.com/acoustic-observation-hub/internal/domain"
)

type JournalEntry struct {
	AlertID string
	Message string
}

func Journal(notices []domain.AlertNotice) []JournalEntry {
	entries := make([]JournalEntry, 0, len(notices))
	for _, notice := range notices {
		entries = append(entries, JournalEntry{AlertID: notice.ID, Message: Format(notice)})
	}
	return entries
}

func Format(notice domain.AlertNotice) string {
	return fmt.Sprintf("rare signal %s (%.2f) for %s", notice.Signal.Label, notice.Signal.Confidence, notice.ObservationID)
}
func HasRareText(entries []JournalEntry) bool {
	for _, entry := range entries {
		if strings.Contains(entry.Message, "rare signal") {
			return true
		}
	}
	return false
}
