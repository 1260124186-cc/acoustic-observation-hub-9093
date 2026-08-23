package app_test

import (
	"example.com/acoustic-observation-hub/internal/alert"
	"example.com/acoustic-observation-hub/internal/analysis"
	"example.com/acoustic-observation-hub/internal/app"
	"example.com/acoustic-observation-hub/internal/domain"
	"example.com/acoustic-observation-hub/internal/ingest"
	"example.com/acoustic-observation-hub/internal/report"
	"example.com/acoustic-observation-hub/internal/store"
	"strings"
	"testing"
	"time"
)

func TestUsableEvidenceDoesNotForceFollowUp(t *testing.T) {
	repository := store.NewRepository()
	queue := analysis.NewQueue(8, 2)
	defer queue.Close()
	service := app.NewService(repository, ingest.NewRecorder(repository), analysis.NewRunner(repository, queue), report.NewBuilder(), alert.NewRouter())
	observation, err := service.CreateObservation(domain.CreateObservationInput{Region: "north marsh", SampleDate: time.Now().UTC().Format("2006-01-02"), Tags: []string{"wetland"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, input := range []domain.AddRecordingInput{{Name: "rare-a.wav", Site: "reed-bed", DurationSeconds: 180}, {Name: "rare-b.wav", Site: "willow-edge", DurationSeconds: 240}, {Name: "night.wav", Site: "open-water", DurationSeconds: 210}} {
		if _, _, err = service.AddRecording(observation.ID, input); err != nil {
			t.Fatalf("add: %v", err)
		}
	}
	fieldReport, _, err := service.Analyze(observation.ID)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	if strings.Contains(fieldReport.Summary, "Follow-up advised") {
		t.Fatalf("usable multi-site evidence unexpectedly requires follow-up: %s", fieldReport.Summary)
	}
}
