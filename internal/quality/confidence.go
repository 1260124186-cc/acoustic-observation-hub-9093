package quality

import (
	"example.com/acoustic-observation-hub/internal/domain"
	"math"
)

func ComputeConfidence(signals []domain.SpeciesSignal) ConfidenceStats {
	if len(signals) == 0 {
		return ConfidenceStats{}
	}
	stats := ConfidenceStats{Minimum: 1}
	total := 0.0
	for _, signal := range signals {
		total += signal.Confidence
		if signal.Confidence < stats.Minimum {
			stats.Minimum = signal.Confidence
		}
		if signal.Confidence > stats.Maximum {
			stats.Maximum = signal.Confidence
		}
		if signal.Rare {
			stats.RareCount++
		}
	}
	stats.Average = math.Round(total/float64(len(signals))*100) / 100
	return stats
}
func ConfidenceScore(stats ConfidenceStats) float64 {
	if stats.Average == 0 {
		return 0
	}
	score := stats.Average
	if stats.Minimum < 0.55 {
		score *= 0.8
	}
	return math.Round(score*100) / 100
}
func ConfidenceNote(stats ConfidenceStats) string {
	if stats.Average == 0 {
		return "no classifier confidence is available"
	}
	if stats.Minimum < 0.55 {
		return "one or more labels need manual review"
	}
	if stats.RareCount > 0 {
		return "rare signal threshold was reached"
	}
	return "classifier confidence is consistent"
}
func ConfidenceBand(value float64) string {
	if value >= 0.85 {
		return "high"
	}
	if value >= 0.65 {
		return "medium"
	}
	return "low"
}
func HasReviewRisk(stats ConfidenceStats) bool { return stats.Minimum > 0 && stats.Minimum < 0.55 }
func ConfidenceRange(stats ConfidenceStats) float64 {
	return math.Round((stats.Maximum-stats.Minimum)*100) / 100
}
func EvidenceWeight(stats ConfidenceStats) int {
	if stats.Average >= 0.85 {
		return 3
	}
	if stats.Average >= 0.65 {
		return 2
	}
	return 1
}
