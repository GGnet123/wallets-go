package server

import (
	"net/http"
	"wallets-go/internal/wallet"

	"wallets-go/internal/handler"
)

type Server struct {
	mux *http.ServeMux
}

func New(registry *wallet.Registry) (*Server, error) {
	s := &Server{
		mux: http.NewServeMux(),
	}
	s.routes(registry)
	return s, nil
}

func (s *Server) routes(registry *wallet.Registry) {
	s.mux.HandleFunc("POST /api/v1/createaddress", handler.CreateAddress(registry))
	s.mux.HandleFunc("POST /api/v1/validateaddress", handler.ValidateAddress(registry))
	s.mux.HandleFunc("POST /api/v1/tx", handler.SignTx(registry))

	s.mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}
