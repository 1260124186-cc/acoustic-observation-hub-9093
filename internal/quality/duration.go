package quality

import (
	"example.com/acoustic-observation-hub/internal/domain"
	"math"
	"sort"
)

func ComputeDurations(recordings []domain.Recording) DurationStats {
	if len(recordings) == 0 {
		return DurationStats{}
	}
	values := make([]int, 0, len(recordings))
	total := 0
	for _, recording := range recordings {
		values = append(values, recording.DurationSeconds)
		total += recording.DurationSeconds
	}
	sort.Ints(values)
	return DurationStats{Total: total, Minimum: values[0], Maximum: values[len(values)-1], Average: math.Round(float64(total)/float64(len(values))*100) / 100}
}
func DurationSpread(stats DurationStats) float64 {
	if stats.Maximum == 0 {
		return 0
	}
	return math.Round(float64(stats.Maximum-stats.Minimum)/float64(stats.Maximum)*100) / 100
}
func DurationScore(stats DurationStats) float64 {
	if stats.Total == 0 {
		return 0
	}
	score := float64(stats.Total) / 360
	if score > 1 {
		score = 1
	}
	if stats.Average < 15 {
		score *= 0.6
	}
	return math.Round(score*100) / 100
}
func HasSufficientDuration(stats DurationStats) bool { return stats.Total >= 90 && stats.Average >= 20 }
func DurationNote(stats DurationStats) string {
	if stats.Total == 0 {
		return "no usable duration"
	}
	if stats.Average < 20 {
		return "recordings are unusually short"
	}
	if stats.Maximum > 1800 {
		return "one recording dominates duration"
	}
	return "duration distribution is within field-study guidance"
}
func NormalizedDuration(total int) int {
	if total < 0 {
		return 0
	}
	if total > 3600 {
		return 3600
	}
	return total
}
func DurationBuckets(recordings []domain.Recording) map[string]int {
	buckets := map[string]int{"short": 0, "medium": 0, "long": 0}
	for _, recording := range recordings {
		switch {
		case recording.DurationSeconds < 30:
			buckets["short"]++
		case recording.DurationSeconds < 180:
			buckets["medium"]++
		default:
			buckets["long"]++
		}
	}
	return buckets
}
