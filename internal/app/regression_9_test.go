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

func TestReportRetainsItsRareAlert(t *testing.T) {
	repository := store.NewRepository()
	queue := analysis.NewQueue(8, 2)
	defer queue.Close()
	service := app.NewService(repository, ingest.NewRecorder(repository), analysis.NewRunner(repository, queue), report.NewBuilder(), alert.NewRouter())
	observation, err := service.CreateObservation(domain.CreateObservationInput{Region: "north marsh", SampleDate: time.Now().UTC().Format("2006-01-02"), Tags: []string{"wetland"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = service.AddRecording(observation.ID, domain.AddRecordingInput{Name: "rare-night-call.wav", Site: "reed-bed", DurationSeconds: 90}); err != nil {
		t.Fatal(err)
	}
	if _, _, err = service.Analyze(observation.ID); err != nil {
		t.Fatalf("analyze: %v", err)
	}
	view, err := service.Report(observation.ID)
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	if len(view.Alerts) != 1 {
		t.Fatalf("alerts = %d, want one alert for completed observation", len(view.Alerts))
	}
	if view.Alerts[0].ObservationID != observation.ID {
		t.Fatalf("alert belongs to %q", view.Alerts[0].ObservationID)
	}
}
