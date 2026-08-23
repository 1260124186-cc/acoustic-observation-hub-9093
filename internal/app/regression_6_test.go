package app_test

import (
	"example.com/acoustic-observation-hub/internal/alert"
	"example.com/acoustic-observation-hub/internal/analysis"
	"example.com/acoustic-observation-hub/internal/app"
	"example.com/acoustic-observation-hub/internal/domain"
	"example.com/acoustic-observation-hub/internal/ingest"
	"example.com/acoustic-observation-hub/internal/report"
	"example.com/acoustic-observation-hub/internal/store"
	"testing"
	"time"
)

func TestAnalysisLeavesObservationReported(t *testing.T) {
	repository := store.NewRepository()
	queue := analysis.NewQueue(8, 2)
	defer queue.Close()
	service := app.NewService(repository, ingest.NewRecorder(repository), analysis.NewRunner(repository, queue), report.NewBuilder(), alert.NewRouter())
	observation, err := service.CreateObservation(domain.CreateObservationInput{Region: "north marsh", SampleDate: time.Now().UTC().Format("2006-01-02"), Tags: []string{"wetland"}})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, _, err = service.AddRecording(observation.ID, domain.AddRecordingInput{Name: "dawn-call.wav", Site: "reed-bed", DurationSeconds: 120}); err != nil {
		t.Fatalf("add: %v", err)
	}
	_, updated, err := service.Analyze(observation.ID)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	if updated.State != domain.StateReported {
		t.Fatalf("analysis returned state %s, want reported", updated.State)
	}
}
