package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"
)

const sayAgainAfter = 10 * time.Second

func (route Route) follow(w http.ResponseWriter, r *http.Request) {
	out := http.NewResponseController(w)
	_ = out.SetReadDeadline(time.Time{})
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	again := time.NewTicker(sayAgainAfter)
	defer again.Stop()
	var said []byte
	for {
		changed := route.Changes.Next()
		if state := route.message(r); !bytes.Equal(state, said) {
			if _, err := w.Write(state); err != nil || out.Flush() != nil { //nolint:gosec // G705: JSON served as text/event-stream
				return
			}
			said = state
		}
		select {
		case <-r.Context().Done():
			return
		case <-changed:
		case <-again.C:
			said = nil
		}
	}
}

func (route Route) message(r *http.Request) []byte {
	state, err := route.Handle(r)
	if err != nil {
		return []byte(": waiting\n\n")
	}
	body, err := json.Marshal(state)
	if err != nil {
		return []byte(": waiting\n\n")
	}
	return append(append([]byte("data: "), body...), '\n', '\n')
}
