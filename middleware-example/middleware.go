package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

/*
Middleware in net/http is a function that takes the next handler in the chain
and returns a new http.Handler that wraps it.

The usual signature is:

	func(next http.Handler) http.Handler

How wrapping works:
  1) You return an http.HandlerFunc that runs on every request.
  2) You can do work before calling next (logging, headers, checks).
  3) You call next.ServeHTTP(w, r) to pass the request down the chain.
  4) After next returns, you can do work after the inner handlers (e.g. log duration).

Execution order for Chain(Logging, SecurityHeaders)(handler):
  The outermost middleware runs first before next and last after next returns.
  So one request looks like: Logging (start) -> SecurityHeaders (start) -> final handler -> SecurityHeaders (end) -> Logging (end).

http.Handler vs http.HandlerFunc:
  - http.Handler is an interface with ServeHTTP(ResponseWriter, *Request).
  - http.HandlerFunc is the type func(ResponseWriter, *Request) with a ServeHTTP method
    that simply invokes the function. You can use it anywhere an http.Handler is expected
    by converting: http.HandlerFunc(myFunc).
*/

// Chain composes middlewares left-to-right: first listed runs outermost.
func Chain(ms ...func(http.Handler) http.Handler) func(http.Handler) http.Handler {
	return func(final http.Handler) http.Handler {
		for i := len(ms) - 1; i >= 0; i-- {
			final = ms[i](final)
		}
		return final
	}
}

type middlewareCtxKey string

const (
	loggingAppliedKey  middlewareCtxKey = "logging_applied"
	securityAppliedKey middlewareCtxKey = "security_headers_applied"
)

// Logging logs HTTP method, path, and request duration.
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ctx := context.WithValue(r.Context(), loggingAppliedKey, true)
		next.ServeHTTP(w, r.WithContext(ctx))
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}

// SecurityHeaders sets common security-related response headers.
func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		ctx := context.WithValue(r.Context(), securityAppliedKey, true)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type okResponse struct {
	OK         bool            `json:"ok"`
	Middleware map[string]bool `json:"middleware"`
	Headers    map[string]string `json:"headers"`
}

// okHandler returns JSON proving middleware execution directly in browser.
func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		resp := okResponse{
			OK: true,
			Middleware: map[string]bool{
				"logging":         r.Context().Value(loggingAppliedKey) == true,
				"securityHeaders": r.Context().Value(securityAppliedKey) == true,
			},
			Headers: map[string]string{
				"X-Content-Type-Options": w.Header().Get("X-Content-Type-Options"),
				"X-Frame-Options":        w.Header().Get("X-Frame-Options"),
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	})
}

func newMux() http.Handler {
	h := Chain(Logging, SecurityHeaders)(okHandler())
	mux := http.NewServeMux()
	mux.Handle("/", h)
	return mux
}
