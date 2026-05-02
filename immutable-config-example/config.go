package main

import (
	"fmt"
	"time"
)

type Config struct {
	Host       string
	Port       int
	Timeout    time.Duration
	MaxRetries int
	Debug      bool
}

func DefaultConfig() Config {
	return Config{
		Host:       "localhost",
		Port:       8080,
		Timeout:    30 * time.Second,
		MaxRetries: 3,
		Debug:      false,
	}
}

type Server struct {
	cfg Config
}

func NewServer(cfg Config) *Server {
	return &Server{cfg: cfg}
}

func (s *Server) Config() Config {
	return s.cfg
}

func (s *Server) Addr() string {
	return fmt.Sprintf("%s:%d", s.cfg.Host, s.cfg.Port)
}
