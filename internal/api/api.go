package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/swaggest/openapi-go"
	"github.com/swaggest/openapi-go/openapi31"

	"github.com/aircast-one/aircast-zerotier/internal/live"
)

const (
	socketName      = "api.sock"
	readTimeout     = 10 * time.Second
	shutdownTimeout = 2 * time.Second
	maxBody         = 1 << 20
)

type Route struct {
	Pattern  string
	Summary  string
	Request  any
	Response any
	Handle   func(r *http.Request) (any, error)
	Changes  *live.Hub
}

type StatusResponse struct {
	Status string `json:"status"`
}

type ErrorResponse struct {
	Error string `json:"error"`
	Field string `json:"field,omitempty"`
}

type Error struct {
	Status int
	Field  string
	Err    error
}

func (e *Error) Error() string { return e.Err.Error() }
func (e *Error) Unwrap() error { return e.Err }

func Unavailable(err error) error { return &Error{Status: http.StatusServiceUnavailable, Err: err} }

func InvalidField(field string, err error) error {
	return &Error{Status: http.StatusBadRequest, Field: field, Err: err}
}

func Decode(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return &Error{Status: http.StatusBadRequest, Err: err}
	}
	return nil
}

func Handler(title string, routes []Route) (http.Handler, error) {
	doc, err := document(title, routes)
	if err != nil {
		return nil, err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /openapi.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(doc)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		answer(w, http.StatusNotFound, ErrorResponse{Error: "no such call: " + r.Method + " " + r.URL.Path})
	})
	for _, route := range routes {
		mux.HandleFunc(route.Pattern, func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBody)
			if route.Changes != nil {
				route.follow(w, r)
				return
			}
			out, err := route.Handle(r)
			if err != nil {
				fail(w, err)
				return
			}
			answer(w, http.StatusOK, out)
		})
	}
	return mux, nil
}

func fail(w http.ResponseWriter, err error) {
	var e *Error
	if errors.As(err, &e) {
		answer(w, e.Status, ErrorResponse{Error: err.Error(), Field: e.Field})
		return
	}
	answer(w, http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
}

func answer(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func (route Route) contentType() string {
	if route.Changes != nil {
		return "text/event-stream"
	}
	return "application/json"
}

func document(title string, routes []Route) ([]byte, error) {
	r := openapi31.NewReflector()
	r.Spec.Info.WithTitle(title).WithVersion("1")
	for _, route := range routes {
		method, path, _ := strings.Cut(route.Pattern, " ")
		oc, err := r.NewOperationContext(method, path)
		if err != nil {
			return nil, err
		}
		oc.SetSummary(route.Summary)
		if route.Request != nil {
			oc.AddReqStructure(route.Request)
		}
		oc.AddRespStructure(route.Response, openapi.WithHTTPStatus(http.StatusOK), openapi.WithContentType(route.contentType()))
		oc.AddRespStructure(ErrorResponse{}, openapi.WithHTTPStatus(http.StatusBadRequest))
		if err := r.AddOperation(oc); err != nil {
			return nil, err
		}
	}
	return r.Spec.MarshalJSON()
}

func Serve(ctx context.Context, dir string, h http.Handler) error {
	path := filepath.Join(dir, socketName)
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	lis, err := (&net.ListenConfig{}).Listen(ctx, "unix", path)
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: h, ReadTimeout: readTimeout}
	stop := context.AfterFunc(ctx, func() {
		wait, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
		defer cancel()
		_ = srv.Shutdown(wait)
	})
	defer stop()
	if err := srv.Serve(lis); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func Main(name string, run func(ctx context.Context, log *slog.Logger, runtimeDir, stateDir string) error) {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil)).With("component", name)
	runtimeDir, stateDir := os.Getenv("RUNTIME_DIRECTORY"), os.Getenv("STATE_DIRECTORY")
	if runtimeDir == "" || stateDir == "" {
		log.Error("RUNTIME_DIRECTORY and STATE_DIRECTORY must be set, as systemd does for its service")
		os.Exit(1)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	log.Info("extension started")
	err := run(ctx, log, runtimeDir, stateDir)
	stop()
	if err != nil {
		log.Error("extension stopped", "err", err)
		os.Exit(1)
	}
}
