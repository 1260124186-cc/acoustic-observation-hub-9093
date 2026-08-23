package quality

import (
	"sort"
	"strings"
)

func CollectNotes(duration DurationStats, diversity float64, sites SiteStats, timeline Timeline, confidence ConfidenceStats, evidence Evidence) []string {
	notes := []string{DurationNote(duration), DiversityNote(diversity, evidence.Signals), SiteNote(sites), CadenceNote(timeline, evidence.Recordings), ConfidenceNote(confidence), IntegrityNote(evidence)}
	return UniqueNotes(notes)
}
func UniqueNotes(notes []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(notes))
	for _, note := range notes {
		note = strings.TrimSpace(note)
		if note != "" && !seen[note] {
			seen[note] = true
			out = append(out, note)
		}
	}
	return out
}
func SortedNotes(notes []string) []string {
	out := append([]string(nil), notes...)
	sort.Strings(out)
	return out
}
func ContainsNote(notes []string, phrase string) bool {
	for _, note := range notes {
		if strings.Contains(note, phrase) {
			return true
		}
	}
	return false
}
func JoinNotes(notes []string) string              { return strings.Join(SortedNotes(notes), "; ") }
func NoteCount(notes []string) int                 { return len(UniqueNotes(notes)) }
func AddNote(notes []string, note string) []string { return UniqueNotes(append(notes, note)) }
