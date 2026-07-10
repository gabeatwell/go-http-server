package server

import "net/http"

// server provides reusable wrapper around http handling
type Server struct {
	Router *http.ServeMux
}

// creates new server instance
func NewServer() *Server {
	return &Server{
		Router: http.NewServeMux(),
	}
}