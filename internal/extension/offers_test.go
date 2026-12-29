package extension

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aircast-one/aircast-zerotier/internal/zerotier"
)

func TestEveryOfferedCallIsServedAsDescribed(t *testing.T) {
	h, err := New(zerotier.New("", "")).API()
	require.NoError(t, err)
	served := httptest.NewRecorder()
	h.ServeHTTP(served, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/openapi.json", nil))
	raw, err := os.ReadFile("../../openapi.json")
	require.NoError(t, err)
	var offered, all struct {
		Paths map[string]map[string]any `json:"paths"`
	}
	require.NoError(t, json.Unmarshal(raw, &offered))
	require.NoError(t, json.Unmarshal(served.Body.Bytes(), &all))
	require.NotEmpty(t, offered.Paths)
	for path, methods := range offered.Paths {
		for method, call := range methods {
			assert.Equal(t, all.Paths[path][method], call, "%s %s", method, path)
		}
	}
}
