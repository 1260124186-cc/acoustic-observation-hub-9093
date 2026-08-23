package analysis

import (
	"hash/fnv"
	"math"
	"sort"
	"strings"

	"example.com/acoustic-observation-hub/internal/domain"
)

type Candidate struct {
	Label      string
	Confidence float64
	Source     string
}

func Score(recording domain.Recording) Candidate {
	h := fnv.New32a()
	_, _ = h.Write([]byte(recording.Checksum + recording.Name + recording.Site))
	value := h.Sum32()
	labels := []string{"marsh-warbler", "nightjar", "tree-frog", "reed-bunting", "otter-call"}
	label := labels[int(value)%len(labels)]
	confidence := 0.52 + float64(value%45)/100
	if strings.Contains(strings.ToLower(recording.Name), "rare") {
		label = "nightjar"
		confidence = 0.91
	}
	return Candidate{Label: label, Confidence: math.Round(confidence*100) / 100, Source: recording.ID}
}

func Aggregate(candidates []Candidate) []domain.SpeciesSignal {
	type total struct {
		count      int
		confidence float64
	}
	grouped := map[string]total{}
	for _, candidate := range candidates {
		entry := grouped[candidate.Label]
		entry.count++
		entry.confidence += candidate.Confidence
		grouped[candidate.Label] = entry
	}
	signals := make([]domain.SpeciesSignal, 0, len(grouped))
	for label, entry := range grouped {
		confidence := math.Round((entry.confidence/float64(entry.count))*100) / 100
		signals = append(signals, domain.SpeciesSignal{Label: label, Confidence: confidence, Recordings: entry.count, Rare: confidence >= 0.82})
	}
	sort.Slice(signals, func(i, j int) bool {
		if signals[i].Confidence == signals[j].Confidence {
			return signals[i].Label < signals[j].Label
		}
		return signals[i].Confidence > signals[j].Confidence
	})
	return signals
}

func SignalLabels(signals []domain.SpeciesSignal) []string {
	labels := make([]string, 0, len(signals))
	for _, signal := range signals {
		labels = append(labels, signal.Label)
	}
	return labels
}
