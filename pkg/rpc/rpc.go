package rpc

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

var client = &http.Client{
	Transport: &http.Transport{
		MaxIdleConns:        256,
		MaxIdleConnsPerHost: 256,
		MaxConnsPerHost:     256,
	},
	Timeout: 30 * time.Second,
}

func Port() string {
	if port := os.Getenv("PORT"); port != "" {
		return port
	}
	return "80"
}

func Heartbeat(w http.ResponseWriter, _ *http.Request) {
	_, _ = w.Write([]byte("Heartbeat\n"))
}

func Handle[Req any, Resp any](fn func(*Req) *Resp) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var req Req
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", http.StatusBadRequest)
			return
		}
		resp := fn(&req)
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			panic(err)
		}
	}
}

func Listen(mux *http.ServeMux) {
	addr := ":" + Port()
	if err := http.ListenAndServe(addr, mux); err != nil {
		panic(err)
	}
}

func Invoke[T any](service, method string, input any) T {
	base := os.Getenv("SVC_" + strings.ToUpper(service))
	if base == "" {
		panic("missing env SVC_" + strings.ToUpper(service))
	}
	body, err := json.Marshal(input)
	if err != nil {
		panic(err)
	}
	url := strings.TrimRight(base, "/") + "/" + strings.TrimPrefix(method, "/")
	resp, err := client.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}
	if resp.StatusCode != http.StatusOK {
		panic(fmt.Sprintf("%s returned %s: %s", url, resp.Status, strings.TrimSpace(string(data))))
	}
	var out T
	if err := json.Unmarshal(data, &out); err != nil {
		panic(err)
	}
	return out
}
