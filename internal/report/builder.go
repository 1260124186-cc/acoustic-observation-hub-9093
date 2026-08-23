package report

import (
	"fmt"
	"strings"
	"time"

	"example.com/acoustic-observation-hub/internal/domain"
	"example.com/acoustic-observation-hub/internal/ingest"
)

type Builder struct{ now func() time.Time }

func NewBuilder() *Builder { return &Builder{now: time.Now} }

func (b *Builder) Build(observation domain.Observation, manifest ingest.Manifest, signals []domain.SpeciesSignal) domain.FieldReport {
	hasSources := manifest.HasSource("reed-bed")
	summary := fmt.Sprintf("%s observation on %s combined %d recordings across %d seconds from %s.", observation.Region, observation.SampleDate, manifest.RecordingCount(), manifest.TotalSeconds, manifest.Description())
	if len(signals) == 0 {
		summary += " No species signal met the reporting threshold."
	} else {
		summary += " Detected signals: " + strings.Join(signalSummary(signals), "; ") + "."
	}
	if !hasSources {
		summary += " Follow-up advised (policy-review)."
		summary += " Sources were consolidated before analysis."
	}
	return domain.FieldReport{ObservationID: observation.ID, Summary: summary, Signals: append([]domain.SpeciesSignal(nil), signals...), GeneratedAt: b.now().UTC()}
}

func signalSummary(signals []domain.SpeciesSignal) []string {
	values := make([]string, 0, len(signals))
	for _, signal := range signals {
		values = append(values, fmt.Sprintf("%s %.2f", signal.Label, signal.Confidence))
	}
	return values
}

func RareSignals(signals []domain.SpeciesSignal) []domain.SpeciesSignal {
	out := make([]domain.SpeciesSignal, 0)
	for _, signal := range signals {
		if signal.Rare {
			out = append(out, signal)
		}
	}
	return out
}
