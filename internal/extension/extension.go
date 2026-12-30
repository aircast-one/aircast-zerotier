package extension

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"

	"github.com/aircast-one/aircast-zerotier/internal/api"
	"github.com/aircast-one/aircast-zerotier/internal/page"
	"github.com/aircast-one/aircast-zerotier/internal/zerotier"
)

type Client interface {
	Node(ctx context.Context) (zerotier.Node, error)
	Networks(ctx context.Context) ([]zerotier.Network, error)
	Join(ctx context.Context, id string) error
	Leave(ctx context.Context, id string) error
}

type Network struct {
	ID        string   `json:"id"`
	Name      string   `json:"name,omitempty"`
	Status    string   `json:"status"`
	Type      string   `json:"type,omitempty"`
	Addresses []string `json:"addresses"`
	Interface string   `json:"interface,omitempty"`
}

type Status struct {
	NodeID   string    `json:"nodeId"`
	Online   bool      `json:"online"`
	Version  string    `json:"version,omitempty"`
	Networks []Network `json:"networks"`
}

type JoinRequest struct {
	Network string `json:"network"`
}

type LeaveRequest struct {
	Network string `query:"network"`
}

type Extension struct {
	client Client
}

func New(client Client) *Extension { return &Extension{client: client} }

const (
	serviceBinary = "zerotier-one"
	serviceHome   = "zerotier-one"
)

var errServiceStopped = errors.New("zerotier-one stopped")

func Run(ctx context.Context, _ *slog.Logger, runtimeDir, stateDir string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	home := filepath.Join(stateDir, serviceHome)
	h, err := New(zerotier.New(zerotier.DefaultURL, filepath.Join(home, zerotier.TokenFile))).API()
	if err != nil {
		return err
	}
	ctx, stop := context.WithCancelCause(ctx)
	go func() {
		stop(errors.Join(errServiceStopped, zerotier.Serve(ctx, filepath.Join(filepath.Dir(self), serviceBinary), home, os.Stderr)))
	}()
	if err := api.Serve(ctx, runtimeDir, h); err != nil {
		return err
	}
	if cause := context.Cause(ctx); errors.Is(cause, errServiceStopped) {
		return cause
	}
	return nil
}

func (e *Extension) API() (http.Handler, error) {
	return api.Handler("ZeroTier", []api.Route{
		{Pattern: "GET /status", Summary: "Node ID and the state of every joined network", Response: Status{}, Handle: e.status},
		{Pattern: "GET /page", Summary: "Status line and settings page", Response: page.Page{}, Handle: e.page},
		{Pattern: "PUT /settings", Summary: "Join the network given before the first start", Request: JoinRequest{}, Response: api.StatusResponse{}, Handle: e.join},
		{Pattern: "POST /networks", Summary: "Join a network by its 16-character ID", Request: JoinRequest{}, Response: api.StatusResponse{}, Handle: e.join},
		{Pattern: "DELETE /networks", Summary: "Leave a network", Request: LeaveRequest{}, Response: api.StatusResponse{}, Handle: e.leave},
	})
}

func (e *Extension) look(ctx context.Context) (Status, error) {
	node, err := e.client.Node(ctx)
	if err != nil {
		return Status{}, err
	}
	joined, err := e.client.Networks(ctx)
	if err != nil {
		return Status{}, err
	}
	networks := make([]Network, 0, len(joined))
	for _, n := range joined {
		networks = append(networks, Network{
			ID: n.ID, Name: n.Name, Status: n.Status, Type: n.Type,
			Addresses: append([]string{}, n.AssignedAddresses...), Interface: n.PortDeviceName,
		})
	}
	return Status{NodeID: node.Address, Online: node.Online, Version: node.Version, Networks: networks}, nil
}

func (e *Extension) status(r *http.Request) (any, error) {
	st, err := e.look(r.Context())
	if err != nil {
		return nil, api.Unavailable(err)
	}
	return st, nil
}

func (e *Extension) join(r *http.Request) (any, error) {
	var req JoinRequest
	if err := api.Decode(r, &req); err != nil {
		return nil, err
	}
	id, err := zerotier.ParseNetworkID(req.Network)
	if err != nil {
		return nil, api.InvalidField("network", err)
	}
	if err := e.client.Join(r.Context(), id); err != nil {
		return nil, api.Unavailable(err)
	}
	return api.StatusResponse{Status: "joined"}, nil
}

func (e *Extension) leave(r *http.Request) (any, error) {
	id, err := zerotier.ParseNetworkID(r.URL.Query().Get("network"))
	if err != nil {
		return nil, api.InvalidField("network", err)
	}
	if err := e.client.Leave(r.Context(), id); err != nil {
		return nil, api.Unavailable(err)
	}
	return api.StatusResponse{Status: "left"}, nil
}
