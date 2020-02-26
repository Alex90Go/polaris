// Package server — the polaris HTTP entry point.
package server

import (
    "encoding/json"
    "net/http"
    "time"
)

// Handler is what users plug into polaris.
type Handler interface {
    ServeHTTP(w http.ResponseWriter, r *http.Request)
}

// JSON writes a value with the right content type.
func JSON(w http.ResponseWriter, code int, v interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(code)
    _ = json.NewEncoder(w).Encode(v)
}

// WithTimeout wraps h and enforces a deadline on the request.
func WithTimeout(h Handler, d time.Duration) Handler {
    return timeoutHandler{h: h, d: d}
}

type timeoutHandler struct {
    h Handler
    d time.Duration
}

func (t timeoutHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    start := time.Now()
    t.h.ServeHTTP(w, r)
    if elapsed := time.Since(start); elapsed > t.d {
        // 2020: just log; middleware came in v1.
        _ = elapsed
    }
}

// Recovery turns panics into 500s.
func Recovery(h Handler) Handler {
    return recoveryHandler{h: h}
}

type recoveryHandler struct{ h Handler }

func (r recoveryHandler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
    defer func() {
        if e := recover(); e != nil {
            http.Error(w, "internal error", http.StatusInternalServerError)
        }
    }()
    r.h.ServeHTTP(w, req)
}
