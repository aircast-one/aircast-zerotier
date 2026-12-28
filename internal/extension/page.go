package extension

import (
	"cmp"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/aircast-one/aircast-zerotier/internal/page"
	"github.com/aircast-one/aircast-zerotier/internal/zerotier"
)

func (e *Extension) page(r *http.Request) (any, error) {
	st, err := e.look(r.Context())
	if err != nil {
		return page.Page{
			Status: page.Status{Text: "Status unknown", Tone: page.ToneAttention},
			Sections: []page.Section{{Title: "This drone", Blocks: []page.Block{
				{Type: page.BlockAlert, Tone: page.ToneProblem, Text: "ZeroTier doesn't answer right now. The networks may still work. If this stays, restart the drone."},
				{Type: page.BlockText, Text: err.Error()},
			}}},
		}, nil
	}
	return page.Page{Status: pageStatus(st), Sections: []page.Section{
		{Title: "This drone", Blocks: droneBlocks(st)},
		{Title: "Networks", Blocks: []page.Block{networkList(st), joinForm()}},
	}}, nil
}

func pageStatus(st Status) page.Status {
	connected := slices.DeleteFunc(slices.Clone(st.Networks), func(n Network) bool { return n.Status != zerotier.StatusOK })
	switch {
	case len(st.Networks) == 0:
		return page.Status{Text: "No network joined", Tone: page.ToneIdle}
	case len(connected) == 1:
		return page.Status{Text: "Connected to " + networkName(connected[0]), Tone: page.ToneOK}
	case len(connected) > 1:
		return page.Status{Text: "Connected to " + strconv.Itoa(len(connected)) + " networks", Tone: page.ToneOK}
	}
	return page.Status{Text: state(st.Networks[0]).Text, Tone: state(st.Networks[0]).Tone}
}

func droneBlocks(st Status) []page.Block {
	blocks := []page.Block{
		{Type: page.BlockText, Text: "A private network lets this drone in after you approve its node ID in the network's member list."},
		{Type: page.BlockDetails, Details: []page.Detail{{Label: "Node ID", Value: cmp.Or(st.NodeID, "—")}}},
	}
	i := slices.IndexFunc(st.Networks, func(n Network) bool { return n.Status == zerotier.StatusOK && firstIPv4(n.Addresses) != "" })
	if i < 0 {
		return blocks
	}
	return append(blocks,
		page.Block{Type: page.BlockText, Text: "Open this drone from " + networkName(st.Networks[i]) + " at:"},
		page.Block{Type: page.BlockAddress, URL: "http://" + firstIPv4(st.Networks[i].Addresses) + "/fly/"},
	)
}

func networkList(st Status) page.Block {
	items := make([]page.Item, 0, len(st.Networks))
	for _, n := range st.Networks {
		items = append(items, page.Item{
			Title:  networkName(n),
			Lines:  networkLines(n, st.NodeID),
			Badges: []page.Badge{state(n)},
			Actions: []page.Form{{
				Label: "Leave", Method: http.MethodDelete, Path: "/networks?" + url.Values{"network": {n.ID}}.Encode(), Success: "Left the network.", Danger: true,
				Confirm: "Leave " + networkName(n) + "? If you opened this page over it, you lose it until somebody joins the drone again from its local network.",
			}},
		})
	}
	return page.Block{Type: page.BlockList, Text: "This drone has not joined a network yet.", Items: items}
}

func networkLines(n Network, nodeID string) []string {
	lines := []string{"Network ID " + n.ID}
	if len(n.Addresses) > 0 {
		lines = append(lines, "Address "+strings.Join(n.Addresses, ", "))
	}
	switch n.Status {
	case zerotier.StatusRequesting, zerotier.StatusAccessDenied:
		lines = append(lines, "Approve node "+nodeID+" in this network's member list.")
	case zerotier.StatusNotFound:
		lines = append(lines, "No network has this ID. Leave it and check the ID.")
	}
	return lines
}

func state(n Network) page.Badge {
	switch n.Status {
	case zerotier.StatusOK:
		return page.Badge{Text: "Connected", Tone: page.ToneOK}
	case zerotier.StatusRequesting:
		return page.Badge{Text: "Requesting access", Tone: page.ToneAttention}
	case zerotier.StatusAccessDenied:
		return page.Badge{Text: "Waiting for approval", Tone: page.ToneAttention}
	case zerotier.StatusAuthRequired:
		return page.Badge{Text: "Sign-in required", Tone: page.ToneAttention}
	case zerotier.StatusNotFound:
		return page.Badge{Text: "Network not found", Tone: page.ToneProblem}
	}
	return page.Badge{Text: cmp.Or(n.Status, "Unknown"), Tone: page.ToneProblem}
}

func joinForm() page.Block {
	return page.Block{Type: page.BlockForm, Form: &page.Form{
		Label: "Join", Method: http.MethodPost, Path: "/networks", Success: "Joined. A private network still has to approve this drone.",
		Fields: []page.Field{{
			Name: "network", Label: "Network ID", Placeholder: "8056c2e21c000001", Required: true,
			Hint: "16 characters, from ZeroTier Central or your own controller.",
		}},
	}}
}

func networkName(n Network) string { return cmp.Or(n.Name, n.ID) }

func firstIPv4(addresses []string) string {
	for _, raw := range addresses {
		if prefix, err := netip.ParsePrefix(raw); err == nil && prefix.Addr().Is4() {
			return prefix.Addr().String()
		}
	}
	return ""
}
