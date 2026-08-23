package httpapi

import (
	"net/http"
	"time"

	"example.com/acoustic-observation-hub/internal/app"
)

type Server struct {
	service *app.Service
	mux     *http.ServeMux
}

func NewServer(service *app.Service) *Server {
	server := &Server{service: service, mux: http.NewServeMux()}
	server.routes()
	return server
}
func (s *Server) Handler() http.Handler { return requestLog(s.mux) }

func requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("X-Observation-Service", "acoustic-observation-hub")
		next.ServeHTTP(writer, request)
	})
}
func ServerConfig() *http.Server {
	return &http.Server{ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
}
