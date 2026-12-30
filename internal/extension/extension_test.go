package extension

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aircast-one/aircast-zerotier/internal/api"
	"github.com/aircast-one/aircast-zerotier/internal/page"
	"github.com/aircast-one/aircast-zerotier/internal/zerotier"
)

const (
	token   = "secret-token"
	nodeID  = "89e92ceee5"
	office  = "8056c2e21c000001"
	pending = "8056c2e21c000002"
)

type service struct {
	mu       sync.Mutex
	networks map[string]zerotier.Network
	refused  int
}

func (s *service) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Header.Get("X-ZT1-Auth") != token {
		s.refused++
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/network/")
	switch {
	case r.Method == http.MethodGet && r.URL.Path == "/status":
		_ = json.NewEncoder(w).Encode(map[string]any{"address": nodeID, "online": true, "version": "1.16.2", "clock": 1})
	case r.Method == http.MethodGet && r.URL.Path == "/network":
		all := []zerotier.Network{}
		for _, key := range []string{office, pending} {
			if n, ok := s.networks[key]; ok {
				all = append(all, n)
			}
		}
		_ = json.NewEncoder(w).Encode(all)
	case r.Method == http.MethodPost && id != r.URL.Path:
		s.networks[id] = zerotier.Network{ID: id, Status: zerotier.StatusRequesting, AssignedAddresses: []string{}}
		_, _ = w.Write([]byte("{}"))
	case r.Method == http.MethodDelete && id != r.URL.Path:
		delete(s.networks, id)
		_, _ = w.Write([]byte(`{"result":true}`))
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func start(t *testing.T, tokenText string, networks ...zerotier.Network) (http.Handler, *service) {
	t.Helper()
	zt := &service{networks: map[string]zerotier.Network{}}
	for _, n := range networks {
		zt.networks[n.ID] = n
	}
	server := httptest.NewServer(zt)
	t.Cleanup(server.Close)
	tokenFile := filepath.Join(t.TempDir(), "authtoken.secret")
	require.NoError(t, os.WriteFile(tokenFile, []byte(tokenText), 0o600))
	h, err := New(zerotier.New(server.URL, tokenFile)).API()
	require.NoError(t, err)
	return h, zt
}

func call[T any](t *testing.T, h http.Handler, method, path, body string) (int, T) {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	var out T
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &out), w.Body.String())
	return w.Code, out
}

func TestStatusReportsTheNodeAndEveryNetwork(t *testing.T) {
	h, _ := start(t, token+"\n",
		zerotier.Network{ID: office, Name: "office", Status: zerotier.StatusOK, Type: "PRIVATE", AssignedAddresses: []string{"10.147.17.5/24"}, PortDeviceName: "ztabcdefgh"},
		zerotier.Network{ID: pending, Status: zerotier.StatusAccessDenied},
	)

	code, st := call[Status](t, h, http.MethodGet, "/status", "")

	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, Status{NodeID: nodeID, Online: true, Version: "1.16.2", Networks: []Network{
		{ID: office, Name: "office", Status: "OK", Type: "PRIVATE", Addresses: []string{"10.147.17.5/24"}, Interface: "ztabcdefgh"},
		{ID: pending, Status: "ACCESS_DENIED", Addresses: []string{}},
	}}, st)
}

func TestStatusSaysSoWhenZeroTierRefusesTheToken(t *testing.T) {
	h, zt := start(t, "wrong")

	code, failure := call[api.ErrorResponse](t, h, http.MethodGet, "/status", "")

	assert.Equal(t, http.StatusServiceUnavailable, code)
	assert.Contains(t, failure.Error, "401")
	assert.Equal(t, 1, zt.refused)
}

func TestJoinAsksZeroTierForTheNetworkAndLeaveDropsIt(t *testing.T) {
	h, zt := start(t, token)

	code, joined := call[api.StatusResponse](t, h, http.MethodPost, "/networks", `{"network":" 8056C2E21C000001 "}`)
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, "joined", joined.Status)
	assert.Contains(t, zt.networks, office)

	code, left := call[api.StatusResponse](t, h, http.MethodDelete, "/networks?network="+office, "")
	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, "left", left.Status)
	assert.Empty(t, zt.networks)
}

func TestJoinAndLeaveRefuseWhatIsNotANetworkID(t *testing.T) {
	h, zt := start(t, token)

	for _, bad := range []string{"", "8056c2e21c00000", "8056c2e21c0000011", "8056c2e21c00000g", "../status"} {
		body, err := json.Marshal(JoinRequest{Network: bad})
		require.NoError(t, err)
		code, failure := call[api.ErrorResponse](t, h, http.MethodPost, "/networks", string(body))
		assert.Equal(t, http.StatusBadRequest, code, bad)
		assert.Equal(t, "network", failure.Field, bad)
	}
	code, failure := call[api.ErrorResponse](t, h, http.MethodDelete, "/networks?network=nope", "")
	assert.Equal(t, http.StatusBadRequest, code)
	assert.Equal(t, "network", failure.Field)
	assert.Empty(t, zt.networks)
}

func TestThePageShowsTheNodeIDAndEachNetworksState(t *testing.T) {
	h, _ := start(t, token,
		zerotier.Network{ID: office, Name: "office", Status: zerotier.StatusOK, AssignedAddresses: []string{"fd80::1/88", "10.147.17.5/24"}},
		zerotier.Network{ID: pending, Status: zerotier.StatusRequesting},
	)

	_, p := call[page.Page](t, h, http.MethodGet, "/page", "")

	assert.Equal(t, page.Status{Text: "Connected to office", Tone: page.ToneOK}, p.Status)
	require.Len(t, p.Sections, 2)
	drone, networks := p.Sections[0].Blocks, p.Sections[1].Blocks
	assert.Equal(t, []page.Detail{{Label: "Node ID", Value: nodeID}}, drone[1].Details)
	assert.Equal(t, "http://10.147.17.5/fly/", drone[3].URL)

	items := networks[0].Items
	require.Len(t, items, 2)
	assert.Equal(t, "office", items[0].Title)
	assert.Equal(t, []string{"Network ID " + office, "Address fd80::1/88, 10.147.17.5/24"}, items[0].Lines)
	assert.Equal(t, []page.Badge{{Text: "Connected", Tone: page.ToneOK}}, items[0].Badges)
	assert.Equal(t, "/networks?network="+office, items[0].Actions[0].Path)
	assert.Equal(t, pending, items[1].Title)
	assert.Equal(t, []page.Badge{{Text: "Requesting access", Tone: page.ToneAttention}}, items[1].Badges)
	assert.Contains(t, items[1].Lines, "Approve node "+nodeID+" in this network's member list.")
	assert.Equal(t, "network", networks[1].Form.Fields[0].Name)
}

func TestThePageStatusFollowsTheNetworks(t *testing.T) {
	for name, tc := range map[string]struct {
		networks []zerotier.Network
		want     page.Status
	}{
		"none":    {nil, page.Status{Text: "No network joined", Tone: page.ToneIdle}},
		"waiting": {[]zerotier.Network{{ID: pending, Status: zerotier.StatusAccessDenied}}, page.Status{Text: "Waiting for approval", Tone: page.ToneAttention}},
		"missing": {[]zerotier.Network{{ID: pending, Status: zerotier.StatusNotFound}}, page.Status{Text: "Network not found", Tone: page.ToneProblem}},
		"two": {[]zerotier.Network{{ID: office, Status: zerotier.StatusOK}, {ID: pending, Status: zerotier.StatusOK}},
			page.Status{Text: "Connected to 2 networks", Tone: page.ToneOK}},
	} {
		h, _ := start(t, token, tc.networks...)
		_, p := call[page.Page](t, h, http.MethodGet, "/page", "")
		assert.Equal(t, tc.want, p.Status, name)
	}
}

func TestThePageSaysSoWhenZeroTierDoesNotAnswer(t *testing.T) {
	h, _ := start(t, "wrong")

	code, p := call[page.Page](t, h, http.MethodGet, "/page", "")

	assert.Equal(t, http.StatusOK, code)
	assert.Equal(t, page.Status{Text: "Status unknown", Tone: page.ToneAttention}, p.Status)
	assert.Equal(t, page.ToneProblem, p.Sections[0].Blocks[0].Tone)
}

func TestTheNetworkFromTheCardIsJoined(t *testing.T) {
	h, zt := start(t, token)
	code, _ := call[api.StatusResponse](t, h, http.MethodPut, "/settings", `{"network":"nonsense"}`)
	assert.Equal(t, http.StatusBadRequest, code)
	code, _ = call[api.StatusResponse](t, h, http.MethodPut, "/settings", `{"network":"`+office+`"}`)
	require.Equal(t, http.StatusOK, code)
	assert.Contains(t, zt.networks, office)
}
