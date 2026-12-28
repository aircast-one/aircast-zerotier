package zerotier

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

const (
	DefaultURL = "http://127.0.0.1:9993"
	TokenFile  = "authtoken.secret"

	StatusOK            = "OK"
	StatusRequesting    = "REQUESTING_CONFIGURATION"
	StatusAccessDenied  = "ACCESS_DENIED"
	StatusNotFound      = "NOT_FOUND"
	StatusAuthRequired  = "AUTHENTICATION_REQUIRED"
	requestTimeout      = 5 * time.Second
	maxAnswer           = 1 << 20
	tokenHeader         = "X-ZT1-Auth" //nolint:gosec // G101: a header name, not a secret
	networkIDCharacters = 16
)

var networkID = regexp.MustCompile(fmt.Sprintf(`^[0-9a-f]{%d}$`, networkIDCharacters))

var ErrNetworkID = errors.New("a network ID is 16 characters, digits and the letters a to f")

type Node struct {
	Address string `json:"address"`
	Online  bool   `json:"online"`
	Version string `json:"version"`
}

type Network struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Status            string   `json:"status"`
	Type              string   `json:"type"`
	AssignedAddresses []string `json:"assignedAddresses"`
	PortDeviceName    string   `json:"portDeviceName"`
}

type Client struct {
	url       string
	tokenFile string
	http      *http.Client
}

func New(url, tokenFile string) *Client {
	return &Client{url: url, tokenFile: tokenFile, http: &http.Client{Timeout: requestTimeout}}
}

func ParseNetworkID(raw string) (string, error) {
	id := strings.ToLower(strings.TrimSpace(raw))
	if !networkID.MatchString(id) {
		return "", ErrNetworkID
	}
	return id, nil
}

func (c *Client) Node(ctx context.Context) (Node, error) {
	var node Node
	return node, c.call(ctx, http.MethodGet, "/status", &node)
}

func (c *Client) Networks(ctx context.Context) ([]Network, error) {
	var networks []Network
	return networks, c.call(ctx, http.MethodGet, "/network", &networks)
}

func (c *Client) Join(ctx context.Context, id string) error {
	return c.call(ctx, http.MethodPost, "/network/"+id, nil)
}

func (c *Client) Leave(ctx context.Context, id string) error {
	return c.call(ctx, http.MethodDelete, "/network/"+id, nil)
}

func (c *Client) call(ctx context.Context, method, path string, out any) error {
	token, err := os.ReadFile(c.tokenFile)
	if err != nil {
		return fmt.Errorf("read the ZeroTier token: %w", err)
	}
	var body io.Reader
	if method == http.MethodPost {
		body = strings.NewReader("{}")
	}
	req, err := http.NewRequestWithContext(ctx, method, c.url+path, body)
	if err != nil {
		return err
	}
	req.Header.Set(tokenHeader, strings.TrimSpace(string(token)))
	resp, err := c.http.Do(req) //nolint:gosec // G704: the ZeroTier service on this device
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	answer, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer))
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("ZeroTier answered %s to %s %s", resp.Status, method, path)
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(answer, out)
}
