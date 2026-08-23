package httpapi

import "net/http"

func (s *Server) demoIngest(writer http.ResponseWriter, request *http.Request) {
	observation, err := s.service.DemoIngest()
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]any{"received": true, "observation": observation, "recording_count": observation.RecordingCount})
}
func (s *Server) demoAnalyze(writer http.ResponseWriter, request *http.Request) {
	fieldReport, observation, err := s.service.DemoAnalyze()
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"reported": observation.State == "reported", "report": fieldReport, "state": observation.State})
}
func (s *Server) demoReport(writer http.ResponseWriter, request *http.Request) {
	result, err := s.service.DemoReport()
	if err != nil {
		writeError(writer, http.StatusInternalServerError, err)
		return
	}
	writeJSON(writer, http.StatusOK, result)
}
