// Package ui serves a page that shows a running COPX program.
package ui

import (
	_ "embed"
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"sync"

	"copx/internal/engine"
)

//go:embed page.html
var page []byte

// Server keeps the latest snapshot and hands it to the page.
type Server struct {
	project string
	http    *http.Server

	mu    sync.Mutex
	state []byte
}

// Start listens on this computer only and returns the address to open.
func Start(port int, project string) (*Server, string, error) {
	listener, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return nil, "", err
	}
	s := &Server{project: project, state: []byte("null")}
	s.http = &http.Server{Handler: s.handler()}
	go s.http.Serve(listener)
	return s, "http://" + listener.Addr().String(), nil
}

// Publish replaces what the page shows.
func (s *Server) Publish(snapshot engine.Snapshot) {
	data, err := json.Marshal(struct {
		Project string `json:"project"`
		engine.Snapshot
	}{s.project, snapshot})
	if err != nil {
		return // only strings and numbers, so this does not happen
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = data
}

// Close stops serving.
func (s *Server) Close() error { return s.http.Close() }

func (s *Server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
	})
	mux.HandleFunc("GET /state", func(w http.ResponseWriter, _ *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Write(s.state)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A web page elsewhere could point its own domain at 127.0.0.1 and read
		// the state, so only local names are answered.
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil || (host != "127.0.0.1" && host != "localhost") {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
