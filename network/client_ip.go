package network

import (
	"net/http"
	"net/netip"
	"os"
	"strings"
	"sync"

	"github.com/deposist/s-ui-x-extended/logger"
)

// ClientIP uses the transport peer unless a configured reverse proxy forwarded
// the request. Walk the chain from that peer to the first untrusted hop.
func ClientIP(r *http.Request) string {
	peer := canonicalClientIP(r.RemoteAddr)
	proxies := parseTrustedProxies()
	if !trustedProxy(proxies, peer) {
		return peer
	}
	fields := r.Header.Values("X-Forwarded-For")
	for i := len(fields) - 1; i >= 0; i-- {
		hops := strings.Split(fields[i], ",")
		for j := len(hops) - 1; j >= 0; j-- {
			hop := canonicalClientIP(hops[j])
			if hop == "" {
				// Entries before an unknown hop cannot be attributed to a trusted proxy.
				return peer
			}
			if !trustedProxy(proxies, hop) {
				return hop
			}
		}
	}
	return peer
}

func RequestIsHTTPS(r *http.Request) bool {
	return r.TLS != nil || (strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https") &&
		trustedProxy(parseTrustedProxies(), canonicalClientIP(r.RemoteAddr)))
}

func canonicalClientIP(value string) string {
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
		value = value[1 : len(value)-1]
	}
	addr, err := netip.ParseAddr(value)
	if err != nil {
		host, portErr := netip.ParseAddrPort(value)
		if portErr != nil {
			return ""
		}
		addr = host.Addr()
	}
	if addr.Zone() != "" {
		return ""
	}
	return addr.Unmap().String()
}

func trustedProxy(prefixes []netip.Prefix, ip string) bool {
	if len(prefixes) == 0 {
		return false
	}
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	for _, prefix := range prefixes {
		if prefix.Contains(addr) {
			return true
		}
	}
	return false
}

var (
	trustedProxiesMu     sync.Mutex
	trustedProxiesRaw    string
	trustedProxiesParsed []netip.Prefix
)

func parseTrustedProxies() []netip.Prefix {
	raw := os.Getenv("SUI_TRUSTED_PROXIES")
	trustedProxiesMu.Lock()
	defer trustedProxiesMu.Unlock()
	if raw == trustedProxiesRaw {
		return trustedProxiesParsed
	}
	trustedProxiesRaw = raw
	if raw == "" {
		trustedProxiesParsed = nil
		return nil
	}
	var parsed []netip.Prefix
	for _, item := range strings.Split(raw, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if prefix, err := netip.ParsePrefix(item); err == nil {
			if prefix.Addr().Is4In6() && prefix.Bits() >= 96 {
				prefix = netip.PrefixFrom(prefix.Addr().Unmap(), prefix.Bits()-96)
			}
			parsed = append(parsed, prefix)
			continue
		}
		if itemAddr, err := netip.ParseAddr(item); err == nil {
			itemAddr = itemAddr.Unmap()
			parsed = append(parsed, netip.PrefixFrom(itemAddr, itemAddr.BitLen()))
			continue
		}
		logger.Warningf("invalid SUI_TRUSTED_PROXIES entry: %q", item)
	}
	trustedProxiesParsed = parsed
	return parsed
}
