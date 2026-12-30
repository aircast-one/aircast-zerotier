package main

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheManifestIsWhatTheStoreTakes(t *testing.T) {
	raw, err := os.ReadFile("../../extension.json")
	require.NoError(t, err)
	var m struct {
		ID, Version, Name, Author, Summary, Category, Without, Source, MinAircast string
		Run, Permissions, Packages, Does, WorksWith                               []string
		Guide                                                                     struct{ Title, URL string }
		Setup                                                                     []struct {
			Name, Label, Type, Hint, Placeholder string
			Required                             bool
		}
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	require.NoError(t, decoder.Decode(&m), "no role and no tunnel: aircastd needs one fixed interface name, and ZeroTier's are random")
	for field, value := range map[string]string{
		"version": m.Version, "name": m.Name, "author": m.Author, "summary": m.Summary, "category": m.Category, "without": m.Without,
		"does": strings.Join(m.Does, ""), "worksWith": strings.Join(m.WorksWith, ""), "guide": m.Guide.Title,
	} {
		assert.NotEmpty(t, value, field)
	}
	assert.Equal(t, "@aircast/zerotier", m.ID)
	assert.Equal(t, []string{"aircast-zerotier"}, m.Run, "package.sh puts the program in the zip under this name")
	assert.Equal(t, []string{"full"}, m.Permissions, "ZeroTier makes network interfaces, which a sandboxed extension can't")
	assert.Equal(t, []string{"openssl", "libstdc++6"}, m.Packages, "the libraries the zerotier-one program in the zip loads")
	assert.LessOrEqual(t, len([]rune(m.Name)), 40)
	assert.LessOrEqual(t, len([]rune(m.Summary)), 140)
	assert.True(t, strings.HasPrefix(m.Guide.URL, "https://"))
	assert.True(t, strings.HasPrefix(m.Source, "https://github.com/"))

	icon, err := os.ReadFile("../../icon.svg")
	require.NoError(t, err)
	var svg struct {
		XMLName xml.Name `xml:"http://www.w3.org/2000/svg svg"`
		ViewBox string   `xml:"viewBox,attr"`
	}
	require.NoError(t, xml.Unmarshal(icon, &svg))
	assert.Equal(t, "0 0 24 24", svg.ViewBox)
}
