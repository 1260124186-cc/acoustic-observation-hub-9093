package store

import (
	"errors"
	"sort"
	"sync"

	"example.com/acoustic-observation-hub/internal/domain"
)

type Repository struct {
	mu           sync.RWMutex
	observations map[string]domain.Observation
	recordings   map[string][]domain.Recording
	runs         map[string]domain.AnalysisRun
	reports      map[string]domain.FieldReport
	alerts       []domain.AlertNotice
}

func NewRepository() *Repository {
	return &Repository{observations: make(map[string]domain.Observation), recordings: make(map[string][]domain.Recording), runs: make(map[string]domain.AnalysisRun), reports: make(map[string]domain.FieldReport)}
}

func (r *Repository) SaveObservation(observation domain.Observation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.observations[observation.ID]; exists {
		return errors.New("observation already exists")
	}
	r.observations[observation.ID] = cloneObservation(observation)
	return nil
}

func (r *Repository) UpdateObservation(observation domain.Observation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.observations[observation.ID]; !exists {
		return errors.New("observation not found")
	}
	r.observations[observation.ID] = cloneObservation(observation)
	return nil
}

func (r *Repository) Observation(id string) (domain.Observation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	observation, exists := r.observations[id]
	if !exists {
		return domain.Observation{}, errors.New("observation not found")
	}
	return cloneObservation(observation), nil
}

func (r *Repository) SaveRecording(recording domain.Recording) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.observations[recording.ObservationID]; !exists {
		return errors.New("observation not found")
	}
	items := r.recordings[recording.ObservationID]
	for _, existing := range items {
		if existing.ID == recording.ID {
			return errors.New("recording already exists")
		}
	}
	r.recordings[recording.ObservationID] = append(items, recording)
	return nil
}

func (r *Repository) Recordings(observationID string) []domain.Recording {
	r.mu.RLock()
	defer r.mu.RUnlock()
	items := append([]domain.Recording(nil), r.recordings[observationID]...)
	sort.Slice(items, func(i, j int) bool { return items[i].CapturedAt.Before(items[j].CapturedAt) })
	return items
}

func (r *Repository) SaveRun(run domain.AnalysisRun) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.runs[run.ID] = run
}
func (r *Repository) Run(id string) (domain.AnalysisRun, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	run, ok := r.runs[id]
	return run, ok
}
func (r *Repository) SaveReport(report domain.FieldReport) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.reports[report.ObservationID] = report
}
func (r *Repository) Report(id string) (domain.FieldReport, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	report, ok := r.reports[id]
	return report, ok
}
func (r *Repository) AddAlert(alert domain.AlertNotice) {
	r.mu.Lock()
	defer r.mu.Unlock()
	// Deduplication is scoped per observation so an alert for the
	// same rare signal in a different, independent observation is
	// still persisted with its own notice.
	for _, existing := range r.alerts {
		if existing.ObservationID == alert.ObservationID && existing.Signal.Label == alert.Signal.Label {
			return
		}
	}
	r.alerts = append(r.alerts, alert)
}
func (r *Repository) Alerts(id string) []domain.AlertNotice {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []domain.AlertNotice
	for _, alert := range r.alerts {
		if alert.ObservationID == id {
			out = append(out, alert)
		}
	}
	return out
}

func cloneObservation(observation domain.Observation) domain.Observation {
	observation.Tags = append([]string(nil), observation.Tags...)
	return observation
}
