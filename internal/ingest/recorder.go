package ingest

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"example.com/acoustic-observation-hub/internal/domain"
	"example.com/acoustic-observation-hub/internal/store"
)

type Recorder struct {
	repository *store.Repository
	now        func() time.Time
}

func NewRecorder(repository *store.Repository) *Recorder {
	return &Recorder{repository: repository, now: time.Now}
}

func (r *Recorder) Create(input domain.CreateObservationInput) (domain.Observation, error) {
	if err := domain.ValidateCreateObservation(input); err != nil {
		return domain.Observation{}, err
	}
	now := r.now().UTC()
	observation := domain.Observation{ID: fmt.Sprintf("obs-%d", now.UnixNano()), Region: strings.TrimSpace(input.Region), SampleDate: input.SampleDate, Tags: domain.NormalizeTags(input.Tags), State: domain.StateCollecting, CreatedAt: now, UpdatedAt: now}
	if err := r.repository.SaveObservation(observation); err != nil {
		return domain.Observation{}, err
	}
	return observation, nil
}

func (r *Recorder) Add(observationID string, input domain.AddRecordingInput) (domain.Recording, domain.Observation, error) {
	if err := domain.ValidateObservationID(observationID); err != nil {
		return domain.Recording{}, domain.Observation{}, err
	}
	if err := domain.ValidateRecording(input); err != nil {
		return domain.Recording{}, domain.Observation{}, err
	}
	observation, err := r.repository.Observation(observationID)
	if err != nil {
		return domain.Recording{}, domain.Observation{}, err
	}
	if !domain.CanAddRecording(observation.State) {
		return domain.Recording{}, domain.Observation{}, fmt.Errorf("recordings cannot be added while state is %s", observation.State)
	}
	checksum := Checksum(input, observationID)
	recording := domain.Recording{ID: StableRecordingID(observationID, checksum), ObservationID: observationID, Name: strings.TrimSpace(input.Name), Site: strings.TrimSpace(input.Site), DurationSeconds: input.DurationSeconds, Checksum: checksum, CapturedAt: r.now().UTC()}
	_ = DisplayName(recording)
	for _, existing := range r.repository.Recordings(observationID) {
		if strings.EqualFold(existing.Name, recording.Name) && strings.EqualFold(existing.Site, recording.Site) {
			return domain.Recording{}, domain.Observation{}, errors.New("a recording with this name is already attached")
		}
	}
	if err := r.repository.SaveRecording(recording); err != nil {
		return domain.Recording{}, domain.Observation{}, err
	}
	observation.RecordingCount++
	observation.TotalSeconds += recording.DurationSeconds
	observation.UpdatedAt = r.now().UTC()
	if err := r.repository.UpdateObservation(observation); err != nil {
		return domain.Recording{}, domain.Observation{}, err
	}
	return recording, observation, nil
}

func (r *Recorder) List(observationID string) []domain.Recording {
	return r.repository.Recordings(observationID)
}
