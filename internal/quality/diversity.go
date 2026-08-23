package quality

import (
	"example.com/acoustic-observation-hub/internal/domain"
	"math"
	"sort"
	"strings"
)

func SignalDiversity(signals []domain.SpeciesSignal) float64 {
	if len(signals) == 0 {
		return 0
	}
	total := 0
	for _, signal := range signals {
		total += signal.Recordings
	}
	if total == 0 {
		return 0
	}
	entropy := 0.0
	for _, signal := range signals {
		p := float64(signal.Recordings) / float64(total)
		entropy -= p * math.Log2(p)
	}
	ceiling := math.Log2(float64(len(signals)))
	if ceiling == 0 {
		return 0.35
	}
	return math.Round((entropy/ceiling)*100) / 100
}
func DiversityScore(value float64, signalCount int) float64 {
	if signalCount == 0 {
		return 0
	}
	score := value
	if signalCount == 1 {
		score *= 0.55
	}
	return math.Round(score*100) / 100
}
func SignalVocabulary(signals []domain.SpeciesSignal) []string {
	labels := make([]string, 0, len(signals))
	for _, signal := range signals {
		labels = append(labels, strings.ToLower(signal.Label))
	}
	sort.Strings(labels)
	return labels
}
func HasDuplicateLabels(signals []domain.SpeciesSignal) bool {
	seen := map[string]bool{}
	for _, label := range SignalVocabulary(signals) {
		if seen[label] {
			return true
		}
		seen[label] = true
	}
	return false
}
func DiversityNote(value float64, count int) string {
	if count == 0 {
		return "analysis produced no signals"
	}
	if value < 0.35 {
		return "signal mix is narrow"
	}
	if value < 0.7 {
		return "signal mix has moderate variation"
	}
	return "signal mix spans several acoustic labels"
}
func RareSignalCount(signals []domain.SpeciesSignal) int {
	count := 0
	for _, signal := range signals {
		if signal.Rare {
			count++
		}
	}
	return count
}
func DominantSignal(signals []domain.SpeciesSignal) string {
	if len(signals) == 0 {
		return ""
	}
	best := signals[0]
	for _, signal := range signals[1:] {
		if signal.Confidence > best.Confidence {
			best = signal
		}
	}
	return best.Label
}
