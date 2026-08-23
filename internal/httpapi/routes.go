package httpapi

import "net/http"

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.health)
	s.mux.HandleFunc("POST /v1/observations", s.createObservation)
	s.mux.HandleFunc("POST /v1/observations/{id}/recordings", s.addRecording)
	s.mux.HandleFunc("POST /v1/observations/{id}/analyze", s.analyze)
	s.mux.HandleFunc("GET /v1/observations/{id}/report", s.report)
	s.mux.HandleFunc("POST /v1/observations/{id}/close", s.close)
	s.mux.HandleFunc("POST /v1/demo/ingest", s.demoIngest)
	s.mux.HandleFunc("POST /v1/demo/analyze", s.demoAnalyze)
	s.mux.HandleFunc("POST /v1/demo/report", s.demoReport)
}

func (s *Server) health(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]string{"status": "ok"})
}
