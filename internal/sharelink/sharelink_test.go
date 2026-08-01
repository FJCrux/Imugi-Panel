// SPDX-License-Identifier: GPL-3.0-or-later

package sharelink

import (
	"net/url"
	"strings"
	"testing"

	pb "github.com/enfein/mieru/v3/pkg/appctl/appctlpb"
	"google.golang.org/protobuf/proto"
)

func testParams() Params {
	return Params{
		Username: "alice",
		Password: "secret",
		Host:     "vpn.example.com",
		PortBindings: []*pb.PortBinding{
			{Port: proto.Int32(2012), Protocol: pb.TransportProtocol_TCP.Enum()},
		},
	}
}

// The profile name must identify the user and server so imported configs are
// recognizable in clients (issue #37) — not a generic "default".
func TestBuildProfileName(t *testing.T) {
	links, err := Build(testParams())
	if err != nil {
		t.Fatal(err)
	}

	const want = "alice@vpn.example.com"

	// Client config JSON carries the profile name and activates it.
	if !strings.Contains(links.ClientConfigJSON, want) {
		t.Errorf("client config does not contain profile name %q:\n%s", want, links.ClientConfigJSON)
	}
	if strings.Contains(links.ClientConfigJSON, `"default"`) {
		t.Errorf("client config still references a \"default\" profile:\n%s", links.ClientConfigJSON)
	}

	// mierus:// links carry it as the "profile" query parameter.
	if len(links.MierusURLs) == 0 {
		t.Fatal("no mierus:// links returned")
	}
	for _, raw := range links.MierusURLs {
		u, err := url.Parse(raw)
		if err != nil {
			t.Fatalf("parse %q: %v", raw, err)
		}
		if got := u.Query().Get("profile"); got != want {
			t.Errorf("mierus profile = %q, want %q (link %s)", got, want, raw)
		}
	}
}
