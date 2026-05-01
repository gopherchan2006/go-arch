package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSecurityHeadersAndJSONBody(t *testing.T) {
	ts := httptest.NewServer(newMux())
	t.Cleanup(ts.Close)

	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if got := resp.Header.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options: want nosniff, got %q", got)
	}
	if got := resp.Header.Get("X-Frame-Options"); got != "DENY" {
		t.Errorf("X-Frame-Options: want DENY, got %q", got)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	var out struct {
		OK         bool              `json:"ok"`
		Middleware map[string]bool   `json:"middleware"`
		Headers    map[string]string `json:"headers"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("invalid JSON: %v body=%s", err, body)
	}
	if !out.OK {
		t.Errorf("expected ok=true, got %#v", out)
	}
	if !out.Middleware["logging"] || !out.Middleware["securityHeaders"] {
		t.Errorf("expected middleware flags true, got %#v", out.Middleware)
	}
	if out.Headers["X-Content-Type-Options"] != "nosniff" {
		t.Errorf("body header mismatch: %#v", out.Headers)
	}
	if out.Headers["X-Frame-Options"] != "DENY" {
		t.Errorf("body header mismatch: %#v", out.Headers)
	}
}
