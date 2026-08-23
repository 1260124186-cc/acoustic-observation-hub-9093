package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"example.com/acoustic-observation-hub/internal/alert"
	"example.com/acoustic-observation-hub/internal/analysis"
	"example.com/acoustic-observation-hub/internal/app"
	"example.com/acoustic-observation-hub/internal/domain"
	"example.com/acoustic-observation-hub/internal/httpapi"
	"example.com/acoustic-observation-hub/internal/ingest"
	"example.com/acoustic-observation-hub/internal/report"
	"example.com/acoustic-observation-hub/internal/store"
)

func TestReportedObservationCanCloseThroughAPI(t *testing.T) {
	repository := store.NewRepository()
	queue := analysis.NewQueue(8, 2)
	defer queue.Close()
	service := app.NewService(repository, ingest.NewRecorder(repository), analysis.NewRunner(repository, queue), report.NewBuilder(), alert.NewRouter())
	observation, err := service.CreateObservation(domain.CreateObservationInput{Region: "north marsh", SampleDate: time.Now().UTC().Format("2006-01-02"), Tags: []string{"wetland"}})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, _, err = service.AddRecording(observation.ID, domain.AddRecordingInput{Name: "evening-call.wav", Site: "reed-bed", DurationSeconds: 120}); err != nil {
		t.Fatalf("add: %v", err)
	}
	if _, observation, err = service.Analyze(observation.ID); err != nil {
		t.Fatalf("analyze: %v", err)
	}
	if observation.State != domain.StateReported {
		t.Fatalf("precondition state = %s", observation.State)
	}

	server := httpapi.NewServer(service)
	closeRequest := httptest.NewRequest(http.MethodPost, "/v1/observations/"+observation.ID+"/close", nil)
	closeResponse := httptest.NewRecorder()
	server.Handler().ServeHTTP(closeResponse, closeRequest)
	if closeResponse.Code != http.StatusOK {
		t.Fatalf("close status = %d: %s", closeResponse.Code, closeResponse.Body.String())
	}
	var closeBody struct {
		State domain.ObservationState `json:"state"`
	}
	if err := json.Unmarshal(closeResponse.Body.Bytes(), &closeBody); err != nil {
		t.Fatalf("decode close: %v", err)
	}
	if closeBody.State != domain.StateClosed {
		t.Fatalf("close response state = %s", closeBody.State)
	}

	reportRequest := httptest.NewRequest(http.MethodGet, "/v1/observations/"+observation.ID+"/report", nil)
	reportResponse := httptest.NewRecorder()
	server.Handler().ServeHTTP(reportResponse, reportRequest)
	if reportResponse.Code != http.StatusOK {
		t.Fatalf("report status = %d: %s", reportResponse.Code, reportResponse.Body.String())
	}
	var reportBody struct {
		Observation domain.Observation `json:"observation"`
	}
	if err := json.Unmarshal(reportResponse.Body.Bytes(), &reportBody); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if reportBody.Observation.State != domain.StateClosed {
		t.Fatalf("persisted report state = %s", reportBody.Observation.State)
	}
}
