package domain

import "time"

type ObservationState string

const (
	StateDraft      ObservationState = "draft"
	StateCollecting ObservationState = "collecting"
	StateAnalyzing  ObservationState = "analyzing"
	StateReported   ObservationState = "reported"
	StateClosed     ObservationState = "closed"
)

type Observation struct {
	ID             string           `json:"id"`
	Region         string           `json:"region"`
	SampleDate     string           `json:"sample_date"`
	Tags           []string         `json:"tags"`
	State          ObservationState `json:"state"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`
	RecordingCount int              `json:"recording_count"`
	TotalSeconds   int              `json:"total_seconds"`
}

type Recording struct {
	ID              string    `json:"id"`
	ObservationID   string    `json:"observation_id"`
	Name            string    `json:"name"`
	Site            string    `json:"site"`
	DurationSeconds int       `json:"duration_seconds"`
	Checksum        string    `json:"checksum"`
	CapturedAt      time.Time `json:"captured_at"`
}

type AnalysisRun struct {
	ID            string     `json:"id"`
	ObservationID string     `json:"observation_id"`
	State         string     `json:"state"`
	StartedAt     time.Time  `json:"started_at"`
	FinishedAt    *time.Time `json:"finished_at,omitempty"`
	Processed     int        `json:"processed"`
}

type SpeciesSignal struct {
	Label      string  `json:"label"`
	Confidence float64 `json:"confidence"`
	Recordings int     `json:"recordings"`
	Rare       bool    `json:"rare"`
}

type FieldReport struct {
	ObservationID string          `json:"observation_id"`
	Summary       string          `json:"summary"`
	Signals       []SpeciesSignal `json:"signals"`
	GeneratedAt   time.Time       `json:"generated_at"`
}

type AlertNotice struct {
	ID            string        `json:"id"`
	ObservationID string        `json:"observation_id"`
	Signal        SpeciesSignal `json:"signal"`
	CreatedAt     time.Time     `json:"created_at"`
}

type CreateObservationInput struct {
	Region     string   `json:"region"`
	SampleDate string   `json:"sample_date"`
	Tags       []string `json:"tags"`
}

type AddRecordingInput struct {
	Name            string `json:"name"`
	Site            string `json:"site"`
	DurationSeconds int    `json:"duration_seconds"`
}
