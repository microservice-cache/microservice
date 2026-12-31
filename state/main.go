package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"sync"
)

const maxRequestBytes = 64 << 20

type store struct {
	mu    sync.RWMutex
	items map[string]string
}

type keyRequest struct {
	Key string `json:"key"`
}

type valueResponse struct {
	Value string `json:"value"`
}

type item struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type batchSetRequest struct {
	Items []item `json:"items"`
}

type batchGetRequest struct {
	Keys []string `json:"keys"`
}

type batchGetItem struct {
	Key   string `json:"key"`
	Value string `json:"value"`
	Found bool   `json:"found"`
}

type batchGetResponse struct {
	Items []batchGetItem `json:"items"`
}

type batchDeleteRequest struct {
	Keys []string `json:"keys"`
}

func main() {
	s := &store{items: make(map[string]string)}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.health)
	mux.HandleFunc("/get", s.get)
	mux.HandleFunc("/set", s.set)
	mux.HandleFunc("/batch/get", s.batchGet)
	mux.HandleFunc("/batch/set", s.batchSet)
	mux.HandleFunc("/batch/delete", s.batchDelete)
	mux.HandleFunc("/flush", s.flush)

	port := os.Getenv("PORT")
	if port == "" {
		port = "80"
	}
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		panic(err)
	}
}

func (s *store) health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (s *store) get(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req keyRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Key == "" {
		http.Error(w, "key is required", http.StatusBadRequest)
		return
	}
	s.mu.RLock()
	value, ok := s.items[req.Key]
	s.mu.RUnlock()
	if !ok {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, valueResponse{Value: value})
}

func (s *store) set(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var it item
	if !decodeJSON(w, r, &it) {
		return
	}
	if it.Key == "" {
		http.Error(w, "key is required", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	s.items[it.Key] = it.Value
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (s *store) batchGet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req batchGetRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	items := make([]batchGetItem, 0, len(req.Keys))
	s.mu.RLock()
	for _, key := range req.Keys {
		if key == "" {
			s.mu.RUnlock()
			http.Error(w, "key is required", http.StatusBadRequest)
			return
		}
		value, ok := s.items[key]
		items = append(items, batchGetItem{Key: key, Value: value, Found: ok})
	}
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, batchGetResponse{Items: items})
}

func (s *store) batchSet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req batchSetRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	s.mu.Lock()
	for _, it := range req.Items {
		if it.Key == "" {
			s.mu.Unlock()
			http.Error(w, "key is required", http.StatusBadRequest)
			return
		}
		s.items[it.Key] = it.Value
	}
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (s *store) batchDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req batchDeleteRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	s.mu.Lock()
	for _, key := range req.Keys {
		delete(s.items, key)
	}
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (s *store) flush(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	s.items = make(map[string]string)
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) bool {
	defer r.Body.Close()
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBytes))
	if err := decoder.Decode(target); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return false
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		http.Error(w, "request body must contain one JSON value", http.StatusBadRequest)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		panic(err)
	}
}
