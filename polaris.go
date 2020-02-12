// Package polaris — a minimal Go service framework.
// One binary, no magic: config -> routes -> run.
//
//\tp := polaris.New("billing", ":8080")
//\tp.Handle("/healthz", func(w http.ResponseWriter, r *http.Request) {
//\t\tw.Write([]byte("ok"))
//\t})
//\tp.Run()
package polaris

import (
    "errors"
    "fmt"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"
)

// Service is a small HTTP service with a fixed route set.
type Service struct {
    Name   string
    Addr   string
    mux    *http.ServeMux
    ready  chan struct{}
}

// New creates a service with the given name and listen address.
func New(name, addr string) *Service {
    return &Service{
        Name:  name,
        Addr:  addr,
        mux:   http.NewServeMux(),
        ready: make(chan struct{}),
    }
}

// Handle registers a route.
func (s *Service) Handle(path string, h http.HandlerFunc) {
    s.mux.HandleFunc(path, h)
    s.mux.HandleFunc(path+"/", h)
}

// Ready signals the service is serving (call from a goroutine).
func (s *Service) Ready() { close(s.ready) }

// Run starts the server and blocks until a signal arrives.
func (s *Service) Run() error {
    srv := &http.Server{
        Addr:         s.Addr,
        Handler:      s,
        ReadTimeout:  10 * time.Second,
        WriteTimeout: 15 * time.Second,
    }

    go func() {
        fmt.Printf("polaris: %s listening on %s\n", s.Name, s.Addr)
        if err := srv.ListenAndServe(); err != nil &&
            !errors.Is(err, http.ErrServerClosed) {
            fmt.Fprintln(os.Stderr, "polaris:", err)
            os.Exit(1)
        }
    }()

    sig := make(chan os.Signal, 1)
    signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
    <-sig
    return s.Shutdown(5 * time.Second)
}

// Shutdown drains in-flight requests.
func (s *Service) Shutdown(d time.Duration) error {
    ctx, cancel := contextWithTimeout(d)
    defer cancel()
    return s.shutdown(ctx)
}

// ServeHTTP wires /healthz and /readyz automatically.
func (s *Service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    switch r.URL.Path {
    case "/healthz":
        fmt.Fprintln(w, "ok")
    case "/readyz":
        select {
        case <-s.ready:
            fmt.Fprintln(w, "ready")
        default:
            w.WriteHeader(http.StatusServiceUnavailable)
            fmt.Fprintln(w, "not ready")
        }
    default:
        s.mux.ServeHTTP(w, r)
    }
}
