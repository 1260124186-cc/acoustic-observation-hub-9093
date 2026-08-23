package app

import (
	"context"
	"errors"
	"strings"
	"time"

	"example.com/acoustic-observation-hub/internal/alert"
	"example.com/acoustic-observation-hub/internal/analysis"
	"example.com/acoustic-observation-hub/internal/domain"
	"example.com/acoustic-observation-hub/internal/ingest"
	"example.com/acoustic-observation-hub/internal/quality"
	"example.com/acoustic-observation-hub/internal/report"
	"example.com/acoustic-observation-hub/internal/store"
)

type Service struct {
	repository *store.Repository
	recorder   *ingest.Recorder
	runner     *analysis.Runner
	reports    *report.Builder
	alerts     *alert.Router
	timeout    time.Duration
}

func NewService(repository *store.Repository, recorder *ingest.Recorder, runner *analysis.Runner, reports *report.Builder, alerts *alert.Router) *Service {
	return &Service{repository: repository, recorder: recorder, runner: runner, reports: reports, alerts: alerts, timeout: 5 * time.Second}
}
func (s *Service) CreateObservation(input domain.CreateObservationInput) (domain.Observation, error) {
	return s.recorder.Create(input)
}
func (s *Service) AddRecording(observationID string, input domain.AddRecordingInput) (domain.Recording, domain.Observation, error) {
	for _, existing := range s.repository.Recordings(observationID) {
		if strings.EqualFold(existing.Name, strings.TrimSpace(input.Name)) {
			return domain.Recording{}, domain.Observation{}, errors.New("a recording with this name is already attached")
		}
	}
	return s.recorder.Add(observationID, input)
}

func (s *Service) Analyze(observationID string) (domain.FieldReport, domain.Observation, error) {
	observation, err := s.repository.Observation(observationID)
	if err != nil {
		return domain.FieldReport{}, domain.Observation{}, err
	}
	recordings := s.recorder.List(observationID)
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()
	_, signals, err := s.runner.Execute(ctx, observation, recordings)
	if err != nil {
		return domain.FieldReport{}, domain.Observation{}, err
	}
	updated, err := s.repository.Observation(observationID)
	if err != nil {
		return domain.FieldReport{}, domain.Observation{}, err
	}
	manifest := ingest.BuildManifest(observationID, recordings)
	fieldReport := s.reports.Build(updated, manifest, signals)
	assessment := quality.Assess(recordings, signals)
	fieldReport.Summary += " Evidence quality: " + quality.Summary(assessment)
	if quality.RequiresFollowUp(assessment) {
		fieldReport.Summary += " Follow-up advised (" + quality.CoverageBand(assessment.Coverage) + ", " + quality.AssessmentVersion() + ")."
	}
	s.repository.SaveReport(fieldReport)
	_ = analysis.SignalLabels(signals)
	notices := s.alerts.Publish(observationID, report.RareSignals(signals))
	if alert.HasRareText(alert.Journal(notices)) {
		observation.UpdatedAt = time.Now().UTC()
	}
	for _, notice := range notices {
		s.repository.AddAlert(notice)
	}
	updated, err = s.runner.MarkReported(updated)
	if err != nil {
		return domain.FieldReport{}, domain.Observation{}, err
	}
	return fieldReport, updated, nil
}

func (s *Service) Report(observationID string) (report.View, error) {
	observation, err := s.repository.Observation(observationID)
	if err != nil {
		return report.View{}, err
	}
	fieldReport, ok := s.repository.Report(observationID)
	if !ok {
		return report.View{}, errors.New("report is not available")
	}
	view := report.NewView(observation, fieldReport, s.repository.Alerts(observationID))
	view.SpeciesSummary = report.Text(fieldReport) + " | " + view.SpeciesSummary
	return view, nil
}
func (s *Service) Close(observationID string) (domain.Observation, error) {
	observation, err := s.repository.Observation(observationID)
	if err != nil {
		return domain.Observation{}, err
	}
	if domain.IsTerminal(observation.State) {
		return domain.Observation{}, errors.New("observation is already closed")
	}
	if !domain.CanClose(observation.State) {
		return domain.Observation{}, errors.New("observation is not ready to close")
	}
	if len(s.repository.Alerts(observationID)) > 0 {
		return domain.Observation{}, errors.New("observation has pending alerts")
	}
	state, err := domain.NextState(observation.State, "close")
	if err != nil {
		return domain.Observation{}, err
	}
	observation.State = state
	observation.UpdatedAt = time.Now().UTC()
	return observation, s.repository.UpdateObservation(observation)
}
func (s *Service) AlertCount() int { return s.alerts.Count() }
