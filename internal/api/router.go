package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/wyw14/cry-138/internal/service"
)

type Server struct {
	runtime *service.Runtime
	router  chi.Router
}

func NewServer(runtime *service.Runtime) *Server {
	server := &Server{runtime: runtime}
	server.router = server.routes()
	return server
}

func (s *Server) routes() chi.Router {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Get("/healthz", s.health)
	router.Route("/api", func(api chi.Router) {
		api.Get("/operations", s.operations)
		api.Post("/operations", s.createOperation)
		api.Get("/equipment", s.equipment)
		api.Get("/interlocks", s.interlocks)
		api.Get("/incidents", s.incidents)
		api.Get("/events", s.events)
	})
	return router
}

func (s *Server) Handler() http.Handler {
	return s.router
}

func (s *Server) Runtime() *service.Runtime {
	return s.runtime
}
