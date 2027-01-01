package server

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/AyaulymAshirbayeva/AP1_assignment2/internal/model"
	"github.com/AyaulymAshirbayeva/AP1_assignment2/internal/store"
)

type Server struct {
	store    *store.Store[string, string]
	requests atomic.Uint64
	started  time.Time
}

func New(dataStore *store.Store[string, string]) *Server {
	return &Server{
		store:   dataStore,
		started: time.Now(),
	}
}

// Register HTTP routes
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /data", s.handlePostData)
	mux.HandleFunc("GET /data", s.handleGetAll)
	mux.HandleFunc("GET /data/{key}", s.handleGetData)
	mux.HandleFunc("DELETE /data/{key}", s.handleDeleteData)
	mux.HandleFunc("GET /stats", s.handleStats)

	return s.countRequests(mux)
}

// H1: POST /data
func (s *Server) handlePostData(w http.ResponseWriter, r *http.Request) {
	var req model.DataRequest

	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{
			Error: "invalid JSON",
		})
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{
			Error: "invalid JSON",
		})
		return
	}

	if req.Key == "" || req.Value == "" {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{
			Error: "key and value are required",
		})
		return
	}

	s.store.Set(req.Key, req.Value)

	writeJSON(w, http.StatusCreated, model.DataResponse{
		Key:   req.Key,
		Value: req.Value,
	})
}

// H2: GET /data
func (s *Server) handleGetAll(w http.ResponseWriter, r *http.Request) {
	data := s.store.Snapshot()

	writeJSON(w, http.StatusOK, data)
}

// H3: GET /data/{key}
func (s *Server) handleGetData(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	value, exists := s.store.Get(key)

	if !exists {
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{
			Error: "key " + key + " not found",
		})
		return
	}

	writeJSON(w, http.StatusOK, model.DataResponse{
		Key:   key,
		Value: value,
	})
}

// H4: DELETE /data/{key}
func (s *Server) handleDeleteData(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")

	value, exists := s.store.Get(key)

	if !exists {
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{
			Error: "key " + key + " not found",
		})
		return
	}

	s.store.Delete(key)

	writeJSON(w, http.StatusOK, model.DataResponse{
		Key:   key,
		Value: value,
	})
}

// H5: GET /stats
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Stats())
}

// Shared JSON response helper
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// C2 and C3: Count every request
func (s *Server) countRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)

		recorder := &responseRecorder{
			header: make(http.Header),
		}

		next.ServeHTTP(recorder, r)

		status := recorder.status
		if status == 0 {
			status = http.StatusOK
		}

		// Convert ServeMux default 404/405 responses to JSON.
		if (status == http.StatusNotFound ||
			status == http.StatusMethodNotAllowed) &&
			recorder.header.Get("Content-Type") != "application/json" {

			recorder.body.Reset()
			recorder.header.Set("Content-Type", "application/json")

			message := "not found"
			if status == http.StatusMethodNotAllowed {
				message = "method not allowed"
			}

			_ = json.NewEncoder(&recorder.body).Encode(
				model.ErrorResponse{Error: message},
			)
		}

		for key, values := range recorder.header {
			for _, value := range values {
				w.Header().Add(key, value)
			}
		}

		w.WriteHeader(status)
		_, _ = io.Copy(w, &recorder.body)
	})
}

type responseRecorder struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (r *responseRecorder) Header() http.Header {
	return r.header
}

func (r *responseRecorder) WriteHeader(status int) {
	if r.status != 0 {
		return
	}

	r.status = status
}

func (r *responseRecorder) Write(data []byte) (int, error) {
	if r.status == 0 {
		r.status = http.StatusOK
	}

	return r.body.Write(data)
}

// Statistics for API
func (s *Server) Stats() model.StatsResponse {
	return model.StatsResponse{
		Requests:      int(s.requests.Load()),
		Keys:          len(s.store.Snapshot()),
		UptimeSeconds: int(time.Since(s.started).Seconds()),
	}
}

// Statistics for background worker
func (s *Server) StatsForWorker() (uint64, int) {
	return s.requests.Load(), len(s.store.Snapshot())
}
