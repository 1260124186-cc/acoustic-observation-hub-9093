package quality

import (
	"example.com/acoustic-observation-hub/internal/domain"
	"strings"
)

func InspectEvidence(recordings []domain.Recording, signals []domain.SpeciesSignal, sites SiteStats) Evidence {
	unique := map[string]struct{}{}
	rare := false
	for _, recording := range recordings {
		if recording.Checksum != "" {
			unique[recording.Checksum] = struct{}{}
		}
	}
	for _, signal := range signals {
		rare = rare || signal.Rare
	}
	return Evidence{Recordings: len(recordings), Signals: len(signals), Sites: sites.Unique, Checksums: len(unique), HasRareSignal: rare}
}
func IntegrityScore(evidence Evidence) float64 {
	if evidence.Recordings == 0 {
		return 0
	}
	score := 0.4
	if evidence.Checksums == evidence.Recordings {
		score += 0.25
	}
	if evidence.Sites > 0 {
		score += 0.15
	}
	if evidence.Signals > 0 {
		score += 0.2
	}
	if score > 1 {
		return 1
	}
	return score
}
func IntegrityNote(evidence Evidence) string {
	if evidence.Recordings == 0 {
		return "no recordings were available for integrity review"
	}
	if evidence.Checksums < evidence.Recordings {
		return "some recordings lack a checksum"
	}
	if evidence.Signals == 0 {
		return "recording evidence is complete but analysis is empty"
	}
	return "recording and analysis evidence are linked"
}
func HasCompleteChecksums(evidence Evidence) bool {
	return evidence.Recordings > 0 && evidence.Recordings == evidence.Checksums
}
func EvidenceSummary(evidence Evidence) string {
	return strings.Join([]string{itoa(evidence.Recordings) + " recordings", itoa(evidence.Signals) + " signals", itoa(evidence.Sites) + " sites"}, ", ")
}
func itoa(value int) string {
	if value == 0 {
		return "0"
	}
	digits := ""
	for value > 0 {
		digits = string(rune('0'+value%10)) + digits
		value /= 10
	}
	return digits
}
func NeedsAttention(evidence Evidence) bool {
	return evidence.Recordings == 0 || evidence.Checksums < evidence.Recordings || evidence.Signals == 0
}
