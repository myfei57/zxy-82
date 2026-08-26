package console

import (
	"context"
	"net/http"
)

type Server struct {
	addr string
	svc  *Services
	http *http.Server
}

func NewServer(addr string, svc *Services) *Server {
	return &Server{addr: addr, svc: svc}
}

func (s *Server) Handler() http.Handler {
	return NewRouter(s)
}

func (s *Server) ListenAndServe() error {
	s.http = &http.Server{Addr: s.addr, Handler: s.Handler()}
	return s.http.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	if s.http == nil {
		return nil
	}
	return s.http.Shutdown(ctx)
}
