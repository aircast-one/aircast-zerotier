package api

import (
	"bufio"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aircast-one/aircast-zerotier/internal/live"
)

func TestAStreamSaysTheStateThenEveryChangeAndOutlivesTheReadTimeout(t *testing.T) {
	var state atomic.Int64
	changes := live.NewHub()
	h, err := Handler("test", []Route{{Pattern: "GET /state/events", Response: 0, Changes: changes, Handle: func(*http.Request) (any, error) {
		if state.Load() == 0 {
			return nil, errors.New("not ready")
		}
		return state.Load(), nil
	}}})
	require.NoError(t, err)
	srv := httptest.NewUnstartedServer(h)
	srv.Config.ReadTimeout = 50 * time.Millisecond
	srv.Start()
	t.Cleanup(srv.Close)

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL+"/state/events", nil)
	require.NoError(t, err)
	res, err := srv.Client().Do(req)
	require.NoError(t, err)
	t.Cleanup(func() { _ = res.Body.Close() })
	lines := bufio.NewScanner(res.Body)
	next := func() string {
		require.True(t, lines.Scan(), "the stream ended")
		line := lines.Text()
		require.True(t, lines.Scan())
		return line
	}
	assert.Equal(t, ": waiting", next())
	<-time.After(2 * srv.Config.ReadTimeout)
	state.Store(1)
	changes.Announce()
	assert.Equal(t, "data: 1", next())
	changes.Announce()
	state.Store(2)
	changes.Announce()
	assert.Equal(t, "data: 2", next())
}
