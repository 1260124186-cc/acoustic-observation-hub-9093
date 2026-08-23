package app

import (
	"fmt"
	"time"

	"example.com/acoustic-observation-hub/internal/domain"
)

func (s *Service) DemoIngest() (domain.Observation, error) {
	observation, err := s.CreateObservation(domain.CreateObservationInput{Region: "north marsh", SampleDate: time.Now().UTC().Format("2006-01-02"), Tags: []string{"wetland", "dawn"}})
	if err != nil {
		return domain.Observation{}, err
	}
	_, observation, err = s.AddRecording(observation.ID, domain.AddRecordingInput{Name: "dawn-rare-call.wav", Site: "reed-bed", DurationSeconds: 75})
	if err != nil {
		return domain.Observation{}, err
	}
	return observation, nil
}

func (s *Service) DemoAnalyze() (domain.FieldReport, domain.Observation, error) {
	observation, err := s.DemoIngest()
	if err != nil {
		return domain.FieldReport{}, domain.Observation{}, err
	}
	return s.Analyze(observation.ID)
}
func (s *Service) DemoReport() (any, error) {
	fieldReport, observation, err := s.DemoAnalyze()
	if err != nil {
		return nil, err
	}
	view, err := s.Report(observation.ID)
	if err != nil {
		return nil, err
	}
	// Alerts are scoped per observation: report this observation's
	// own notices and count rather than the global alert total,
	// so an independent observation's prior activity cannot
	// suppress this report's rare-signal notice.
	return map[string]any{"demo_label": DemoLabel(observation), "observation": observation, "report": fieldReport, "species_summary": view.SpeciesSummary, "alerts": view.Alerts, "alert_count": len(view.Alerts)}, nil
}
func DemoLabel(observation domain.Observation) string {
	return fmt.Sprintf("%s:%s", observation.ID, observation.State)
}
