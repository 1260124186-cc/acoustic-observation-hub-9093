package report

import (
	"fmt"
	"strings"

	"example.com/acoustic-observation-hub/internal/domain"
)

type View struct {
	Observation    domain.Observation   `json:"observation"`
	Report         domain.FieldReport   `json:"report"`
	Alerts         []domain.AlertNotice `json:"alerts"`
	SpeciesSummary string               `json:"species_summary"`
}

func NewView(observation domain.Observation, report domain.FieldReport, alerts []domain.AlertNotice) View {
	return View{Observation: observation, Report: report, Alerts: alerts, SpeciesSummary: Summary(report.Signals)}
}

func Summary(signals []domain.SpeciesSignal) string {
	if len(signals) == 0 {
		return "no classified signals"
	}
	parts := make([]string, 0, len(signals))
	for _, signal := range signals {
		rarity := "observed"
		if signal.Rare {
			rarity = "rare"
		}
		parts = append(parts, fmt.Sprintf("%s:%s", signal.Label, rarity))
	}
	return strings.Join(parts, ",")
}

func Text(report domain.FieldReport) string { return report.Summary }
