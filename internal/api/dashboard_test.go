// SPDX-License-Identifier: GPL-3.0-or-later

package api

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIsLoopback(t *testing.T) {
	cases := map[string]bool{
		"localhost:8686":    true,
		"127.0.0.1:8686":    true,
		"127.0.0.1":         true,
		"[::1]:8686":        true,
		"203.0.113.10:8686": false,
		"vpn.example.com":   false,
		"10.0.0.5:8686":     false,
	}
	for host, want := range cases {
		r := httptest.NewRequest("GET", "/api/dashboard", nil)
		r.Host = host
		if got := isLoopback(r); got != want {
			t.Errorf("isLoopback(%q) = %v, want %v", host, got, want)
		}
	}
}

func TestDefaultPortWarning(t *testing.T) {
	env := newTestEnv(t)
	cases := []struct {
		name       string
		panelPort  string
		trustProxy bool
		want       bool
	}{
		{"default port, direct exposure", "8686", false, true},
		{"default port, behind trusted proxy", "8686", true, false},
		{"custom port, direct exposure", "9000", false, false},
		{"custom port, behind trusted proxy", "9000", true, false},
	}
	for _, c := range cases {
		env.srv.PanelPort = c.panelPort
		env.srv.TrustProxy = c.trustProxy
		r := httptest.NewRequest("GET", "/api/dashboard", nil)
		warned := false
		for _, w := range env.srv.hardeningWarnings(r) {
			if strings.Contains(w, "default port 8686") {
				warned = true
			}
		}
		if warned != c.want {
			t.Errorf("%s: default-port warning = %v, want %v", c.name, warned, c.want)
		}
	}
}

func TestConnectionIsSecure(t *testing.T) {
	cases := []struct {
		name       string
		tls        bool
		trustProxy bool
		xfProto    string
		want       bool
	}{
		{"native tls", true, false, "", true},
		{"plain http", false, false, "", false},
		{"forwarded https, proxy trusted", false, true, "https", true},
		{"forwarded https, proxy untrusted", false, false, "https", false},
		{"forwarded http, proxy trusted", false, true, "http", false},
		{"no forwarded header, proxy trusted", false, true, "", false},
	}
	for _, c := range cases {
		s := &Server{TLSEnabled: c.tls, TrustProxy: c.trustProxy}
		r := httptest.NewRequest("GET", "/api/dashboard", nil)
		if c.xfProto != "" {
			r.Header.Set("X-Forwarded-Proto", c.xfProto)
		}
		if got := s.connectionIsSecure(r); got != c.want {
			t.Errorf("%s: connectionIsSecure = %v, want %v", c.name, got, c.want)
		}
	}
}
