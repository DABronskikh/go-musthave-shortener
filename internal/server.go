package internal

import (
	"context"
	"net/http"

	"github.com/DABronskikh/go-musthave-shortener/internal/handler"
)

type Server struct {
	mux *http.ServeMux
	ctx context.Context
	h   *handler.Handler
}

func NewServer(mux *http.ServeMux, ctx context.Context) *Server {
	return &Server{
		mux: mux,
		ctx: ctx,
		h:   handler.NewHandler(),
	}
}

func (s *Server) Init() {
	s.mux.HandleFunc("/", s.h.Shortener)
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}
