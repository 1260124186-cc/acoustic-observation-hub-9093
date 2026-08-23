package httpapi

import (
	"net/http"

	"example.com/acoustic-observation-hub/internal/domain"
)

func (s *Server) createObservation(writer http.ResponseWriter, request *http.Request) {
	var input domain.CreateObservationInput
	if err := readJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	observation, err := s.service.CreateObservation(input)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"observation": observation, "state": observation.State})
}
func (s *Server) addRecording(writer http.ResponseWriter, request *http.Request) {
	var input domain.AddRecordingInput
	if err := readJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	recording, observation, err := s.service.AddRecording(request.PathValue("id"), input)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"received": recording, "recording_count": observation.RecordingCount, "total_seconds": observation.TotalSeconds})
}
func (s *Server) analyze(writer http.ResponseWriter, request *http.Request) {
	fieldReport, observation, err := s.service.Analyze(request.PathValue("id"))
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"report": fieldReport, "state": observation.State})
}
func (s *Server) report(writer http.ResponseWriter, request *http.Request) {
	view, err := s.service.Report(request.PathValue("id"))
	if err != nil {
		writeError(writer, http.StatusNotFound, err)
		return
	}
	// Alerts are scoped per observation. Do not strip them from
	// the report view: each independent observation must surface its
	// own rare-signal notices without suppression by global state.
	writeJSON(writer, http.StatusOK, view)
}
func (s *Server) close(writer http.ResponseWriter, request *http.Request) {
	observation, err := s.service.Close(request.PathValue("id"))
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"observation": observation, "state": observation.State})
}
