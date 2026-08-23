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

func TestCompletedAnalysisCanBeReadAsReport(t *testing.T) {
	repository := store.NewRepository()
	queue := analysis.NewQueue(8, 2)
	defer queue.Close()
	service := app.NewService(repository, ingest.NewRecorder(repository), analysis.NewRunner(repository, queue), report.NewBuilder(), alert.NewRouter())
	observation, err := service.CreateObservation(domain.CreateObservationInput{Region: "north marsh", SampleDate: time.Now().UTC().Format("2006-01-02"), Tags: []string{"wetland"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = service.AddRecording(observation.ID, domain.AddRecordingInput{Name: "dawn-call.wav", Site: "reed-bed", DurationSeconds: 120}); err != nil {
		t.Fatal(err)
	}
	if _, _, err = service.Analyze(observation.ID); err != nil {
		t.Fatalf("analyze: %v", err)
	}
	view, err := service.Report(observation.ID)
	if err != nil {
		t.Fatalf("read completed report: %v", err)
	}
	if view.Report.ObservationID != observation.ID {
		t.Fatalf("report id = %q", view.Report.ObservationID)
	}
}
