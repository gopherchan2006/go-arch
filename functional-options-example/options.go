package main

import "time"

type Server struct {
	host    string
	port    int
	timeout time.Duration
	maxConn int
}

type Option func(*Server)

func WithHost(h string) Option {
	return func(s *Server) { s.host = h }
}

func WithPort(p int) Option {
	return func(s *Server) { s.port = p }
}

func WithTimeout(t time.Duration) Option {
	return func(s *Server) { s.timeout = t }
}

func WithMaxConn(n int) Option {
	return func(s *Server) { s.maxConn = n }
}

func NewServer(opts ...Option) *Server {
	s := &Server{
		host:    "localhost",
		port:    8080,
		timeout: 30 * time.Second,
		maxConn: 100,
	}
	for _, o := range opts {
		o(s)
	}
	return s
}

func (s *Server) Host() string        { return s.host }
func (s *Server) Port() int           { return s.port }
func (s *Server) Timeout() time.Duration { return s.timeout }
func (s *Server) MaxConn() int        { return s.maxConn }
