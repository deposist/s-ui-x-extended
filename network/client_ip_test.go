package network

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCanonicalClientIPNormalizesMappedAndRejectsZones(t *testing.T) {
	cases := map[string]string{
		"::ffff:192.0.2.10":   "192.0.2.10",
		"[::ffff:192.0.2.10]": "192.0.2.10",
		"2001:db8::1":         "2001:db8::1",
		"fe80::1%eth0":        "",
		"not-ip":              "",
		"":                    "",
	}
	for input, want := range cases {
		if got := canonicalClientIP(input); got != want {
			t.Fatalf("canonicalClientIP(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestClientIPUsesAllForwardedHeaderFields(t *testing.T) {
	t.Setenv("SUI_TRUSTED_PROXIES", "10.0.0.0/8, 2001:db8::5")
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "[2001:db8::5]:443"
	req.Header.Add("X-Forwarded-For", "192.0.2.1")
	req.Header.Add("X-Forwarded-For", "198.51.100.7, 10.1.2.3")
	if got := ClientIP(req); got != "198.51.100.7" {
		t.Fatalf("client address = %q", got)
	}
}

func TestClientIPStopsAtUnverifiedForwardedHop(t *testing.T) {
	t.Setenv("SUI_TRUSTED_PROXIES", "::ffff:10.0.0.0/104")
	for _, tc := range []struct{ chain, want string }{
		{"192.0.2.1, 198.51.100.7:8080, 10.1.2.3", "198.51.100.7"},
		{"192.0.2.1, [2001:db8::2]:8080", "2001:db8::2"},
		{"192.0.2.1, unknown, 10.1.2.3", "10.1.2.4"},
		{"192.0.2.1, [198.51.100.7", "10.1.2.4"},
		{"192.0.2.1, fe80::1%eth0", "10.1.2.4"},
	} {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "10.1.2.4:443"
		req.Header.Set("X-Forwarded-For", tc.chain)
		if got := ClientIP(req); got != tc.want {
			t.Errorf("client for %q = %q, want %q", tc.chain, got, tc.want)
		}
	}
}
