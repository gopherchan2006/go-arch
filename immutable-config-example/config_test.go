package main

import (
	"testing"
	"time"
)

func TestServer_UsesPassedConfig(t *testing.T) {
	cfg := Config{
		Host:       "example.com",
		Port:       9090,
		Timeout:    10 * time.Second,
		MaxRetries: 5,
		Debug:      true,
	}
	srv := NewServer(cfg)
	got := srv.Config()
	if got != cfg {
		t.Fatalf("expected %+v, got %+v", cfg, got)
	}
}

func TestServer_MutatingCallerConfigDoesNotAffectServer(t *testing.T) {
	cfg := DefaultConfig()
	srv := NewServer(cfg)

	cfg.Port = 9999
	cfg.Host = "tampered"

	if srv.Config().Port != 8080 {
		t.Fatalf("server port should be 8080, got %d", srv.Config().Port)
	}
	if srv.Config().Host != "localhost" {
		t.Fatalf("server host should be localhost, got %s", srv.Config().Host)
	}
}

func TestServer_Addr(t *testing.T) {
	srv := NewServer(DefaultConfig())
	if srv.Addr() != "localhost:8080" {
		t.Fatalf("expected localhost:8080, got %s", srv.Addr())
	}
}

func TestDefaultConfig_Values(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.MaxRetries != 3 {
		t.Fatalf("expected MaxRetries=3, got %d", cfg.MaxRetries)
	}
	if cfg.Timeout != 30*time.Second {
		t.Fatalf("expected Timeout=30s, got %s", cfg.Timeout)
	}
}
