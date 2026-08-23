package app_test

import (
	"testing"
	"time"

	"example.com/acoustic-observation-hub/internal/alert"
	"example.com/acoustic-observation-hub/internal/analysis"
	"example.com/acoustic-observation-hub/internal/app"
	"example.com/acoustic-observation-hub/internal/domain"
	"example.com/acoustic-observation-hub/internal/ingest"
	"example.com/acoustic-observation-hub/internal/report"
	"example.com/acoustic-observation-hub/internal/store"
)

func TestObservationLifecycleProducesReport(t *testing.T) {
	repository := store.NewRepository()
	queue := analysis.NewQueue(8, 2)
	defer queue.Close()
	service := app.NewService(repository, ingest.NewRecorder(repository), analysis.NewRunner(repository, queue), report.NewBuilder(), alert.NewRouter())
	observation, err := service.CreateObservation(domain.CreateObservationInput{Region: "north marsh", SampleDate: time.Now().UTC().Format("2006-01-02"), Tags: []string{"wetland"}})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	_, observation, err = service.AddRecording(observation.ID, domain.AddRecordingInput{Name: "rare-night-call.wav", Site: "reed-bed", DurationSeconds: 90})
	if err != nil {
		t.Fatalf("add recording: %v", err)
	}
	fieldReport, observation, err := service.Analyze(observation.ID)
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	if observation.State != domain.StateReported {
		t.Fatalf("state = %s", observation.State)
	}
	if len(fieldReport.Signals) == 0 {
		t.Fatal("expected signals")
	}
	view, err := service.Report(observation.ID)
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	if view.SpeciesSummary == "" {
		t.Fatal("expected summary")
	}
}
