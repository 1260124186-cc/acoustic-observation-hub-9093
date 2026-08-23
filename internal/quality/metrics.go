package quality

import (
	"math"
	"sort"

	"example.com/acoustic-observation-hub/internal/domain"
)

type Metrics struct {
	RecordingDensity float64
	SignalYield      float64
	RareYield        float64
	SiteEvenness     float64
	TemporalSpread   float64
	ConfidenceSpread float64
	Composite        float64
	Bands            []string
}

func Measure(recordings []domain.Recording, signals []domain.SpeciesSignal, assessment Assessment, provenance Provenance) Metrics {
	durations := ComputeDurations(recordings)
	sites := ComputeSites(recordings)
	confidence := ComputeConfidence(signals)
	timeline := ComputeTimeline(recordings)
	density := recordingDensity(len(recordings), durations.Total)
	yield := signalYield(len(signals), len(recordings))
	rare := rareYield(RareSignalCount(signals), len(recordings))
	evenness := siteEvenness(sites)
	temporal := temporalSpread(timeline, len(recordings))
	confidenceSpread := confidenceDispersion(confidence)
	composite := compositeMetric(density, yield, rare, evenness, temporal, confidenceSpread, assessment, provenance)
	bands := metricBands(density, yield, rare, evenness, temporal, confidenceSpread, composite)
	return Metrics{RecordingDensity: density, SignalYield: yield, RareYield: rare, SiteEvenness: evenness, TemporalSpread: temporal, ConfidenceSpread: confidenceSpread, Composite: composite, Bands: bands}
}

func recordingDensity(count, totalSeconds int) float64 {
	if totalSeconds <= 0 {
		return 0
	}
	return round(float64(count) / (float64(totalSeconds) / 60))
}

func signalYield(signalCount, recordingCount int) float64 {
	if recordingCount == 0 {
		return 0
	}
	return round(float64(signalCount) / float64(recordingCount))
}

func rareYield(rareCount, recordingCount int) float64 {
	if recordingCount == 0 {
		return 0
	}
	return round(float64(rareCount) / float64(recordingCount))
}

func siteEvenness(stats SiteStats) float64 {
	if stats.Unique == 0 {
		return 0
	}
	if stats.Unique == 1 {
		return round(1 - stats.Dominance)
	}
	return round(1 - stats.Dominance + 1/float64(stats.Unique))
}

func temporalSpread(timeline Timeline, recordingCount int) float64 {
	if recordingCount < 2 || timeline.SpanSeconds <= 0 {
		return 0
	}
	perRecording := float64(timeline.SpanSeconds) / float64(recordingCount-1)
	if perRecording > 1800 {
		perRecording = 1800
	}
	return round(perRecording / 1800)
}

func confidenceDispersion(stats ConfidenceStats) float64 {
	if stats.Maximum == 0 {
		return 0
	}
	return round(stats.Maximum - stats.Minimum)
}

func compositeMetric(density, yield, rare, evenness, temporal, spread float64, assessment Assessment, provenance Provenance) float64 {
	value := density*0.12 + yield*0.18 + rare*0.08 + evenness*0.16 + temporal*0.14 + (1-spread)*0.12
	value += assessment.Integrity * 0.12
	if provenance.Complete {
		value += 0.08
	}
	if value > 1 {
		value = 1
	}
	return round(value)
}

func metricBands(values ...float64) []string {
	bands := make([]string, 0, len(values))
	for _, value := range values {
		bands = append(bands, metricBand(value))
	}
	sort.Strings(bands)
	return bands
}

func metricBand(value float64) string {
	switch {
	case value >= 0.8:
		return "high"
	case value >= 0.45:
		return "mid"
	default:
		return "low"
	}
}

func round(value float64) float64 {
	return math.Round(value*100) / 100
}

func (m Metrics) Strong() bool {
	return m.Composite >= 0.7 && m.RecordingDensity > 0
}

func (m Metrics) PrimaryBand() string {
	if len(m.Bands) == 0 {
		return "low"
	}
	return m.Bands[len(m.Bands)-1]
}

func MetricDescription(metrics Metrics) string {
	parts := make([]string, 0, 7)
	values := []struct {
		name  string
		value float64
	}{
		{"density", metrics.RecordingDensity},
		{"signal-yield", metrics.SignalYield},
		{"rare-yield", metrics.RareYield},
		{"site-evenness", metrics.SiteEvenness},
		{"temporal-spread", metrics.TemporalSpread},
		{"confidence-spread", metrics.ConfidenceSpread},
		{"composite", metrics.Composite},
	}
	for _, item := range values {
		parts = append(parts, item.name+":"+metricBand(item.value))
	}
	return joinMetricParts(parts)
}

func joinMetricParts(parts []string) string {
	if len(parts) == 0 {
		return "no metrics"
	}
	result := parts[0]
	for _, part := range parts[1:] {
		result += "," + part
	}
	return result
}
