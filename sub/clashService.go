package sub

import (
	"fmt"
	"strings"
	"time"

	"github.com/deposist/s-ui-x-extended/core/capabilities"
	"github.com/deposist/s-ui-x-extended/logger"
	"github.com/deposist/s-ui-x-extended/service"
	"github.com/deposist/s-ui-x-extended/util"
	"github.com/deposist/s-ui-x-extended/util/common"

	"gopkg.in/yaml.v3"
)

// asBool returns v as a bool, or false when v is nil or not a bool. Clash config
// maps come from operator/import-supplied outbound data and may be malformed;
// these accessors keep a bad value from panicking the subscription goroutine.
func asBool(v interface{}) bool {
	b, _ := v.(bool)
	return b
}

// asString returns v as a string, or "" when v is nil or not a string.
func asString(v interface{}) string {
	s, _ := v.(string)
	return s
}

type ClashService struct {
	service.SettingService
	JsonService
	LinkService
}

const basicClashConfig = `mixed-port: 7890
allow-lan: false
mode: rule
log-level: info
external-controller: 127.0.0.1:9090
tun:
  enable: true
  stack: system
  auto-route: true
  auto-detect-interface: true
  dns-hijack:
    - any:53
dns:
  enable: true
  ipv6: false
  enhanced-mode: fake-ip
  fake-ip-range: 198.18.0.1/16
  default-nameserver:
    - 8.8.8.8
    - 1.1.1.1
  nameserver:
    - https://doh.pub/dns-query
    - https://1.0.0.1/dns-query
  fallback:
    - tcp://9.9.9.9:53
  fake-ip-filter:
    - "*.lan"
    - localhost
    - "*.local"
rules:
  - GEOIP,Private,DIRECT
  - MATCH,Proxy
`

const ProxyGroups = `- name: Proxy
  type: select
  proxies: []
- name: Auto
  type: url-test
  proxies: []
  url: http://www.gstatic.com/generate_204
  interval: 300
  tolerance: 50
`

var proxyGroupsConfig = ProxyGroups

// clashProxyTypes is the set of outbound types ConvertToClashMeta expresses as
// complete mihomo/clash-meta proxies, derived from the capability manifest
// (outbound rows with clashDelivery=proxy) so the converter and the generated
// frontend list cannot drift apart. Types outside this set (mieru, sudoku, ssh,
// trusttunnel, naive, shadowtls, ...) are deliberately skipped with a logged
// reason: the panel must not hand a client a proxy definition the format cannot
// actually carry.
var clashProxyTypes = capabilities.ClashProxyTypes()

// ClashRepresentable reports whether the clash/clash-meta subscription can carry
// the given outbound type. The panel surfaces the complement of this set in the
// delivery dialog, so an operator sees which nodes a format drops.
func ClashRepresentable(protocol string) bool {
	_, ok := clashProxyTypes[protocol]
	return ok
}

func (s *ClashService) GetClash(subId string) (*string, []string, error) {
	if err := formatClash.checkEnabled(&s.SettingService); err != nil {
		return nil, nil, err
	}
	revision := subscriptionCacheRevision()
	now := time.Now()
	cacheKey := subscriptionCacheKey{formatClash, subId}
	if body, headers, ok := subscriptionCacheGet(cacheKey, now); ok {
		return &body, headers, nil
	}
	client, inDatas, err := s.getData(subId)
	if err != nil {
		return nil, nil, err
	}

	outbounds, outTags, err := s.getOutbounds(client.Config, inDatas)
	if err != nil {
		return nil, nil, err
	}

	links := s.LinkService.collectLinks(&client.Links, "external", "")
	// Nodes a client is assigned to contribute their own links, so a Clash or
	// JSON subscription covers the main server and the fleet just like the
	// plain one does.
	nodeLinks, linkDeadline := service.ClientNodeLinksWithDeadline(client)
	for _, nodeLink := range nodeLinks {
		links = append(links, nodeLink["uri"])
	}
	tagNumEnable := 0
	if len(links) > 1 {
		tagNumEnable = 1
	}
	for index, link := range links {
		json, tag, err := util.GetOutbound(link, (index+1)*tagNumEnable)
		if err != nil {
			// The link itself carries the client's credentials, so only its
			// position and the reason are logged.
			logger.Warningf("subscription: clash format skipped external link #%d: %v", index+1, err)
			continue
		}
		if len(tag) == 0 {
			logger.Warningf("subscription: clash format skipped external link #%d: outbound has no tag", index+1)
			continue
		}
		*outbounds = append(*outbounds, *json)
		*outTags = append(*outTags, tag)
	}

	basicConfig, err := s.getClashConfig()
	if err != nil || len(basicConfig) == 0 {
		basicConfig = basicClashConfig
	}

	resultStr, err := s.ConvertToClashMeta(outbounds, basicConfig)
	if err != nil {
		return nil, nil, err
	}

	headers := safeSubscriptionHeaders(buildClientHeaders(client, cachedSubDisplaySettings(&s.SettingService, now)))
	if client.SubSecret == subId {
		subscriptionCacheSet(cacheKey, resultStr, headers, now, revision, linkDeadline)
	}

	return &resultStr, headers, nil
}

func (s *ClashService) getClashConfig() (string, error) {
	subClashExt, err := s.SettingService.GetSubClashExt()
	if err != nil {
		return "", err
	}

	return subClashExt, nil
}

func (s *ClashService) ConvertToClashMeta(outbounds *[]map[string]interface{}, basicConfig string) (string, error) {
	var proxies []interface{}
	proxyTags := make([]string, 0)
	// Nodes this format cannot carry. They are reported in the rendered config so
	// the omission is visible where the operator downloads it, not only in the
	// server log.
	var omitted []string
	for _, obMap := range *outbounds {

		t, _ := obMap["type"].(string)
		if t == "selector" || t == "urltest" || t == "direct" {
			continue
		}
		// A proxy the converter cannot fully express (credentials, transport,
		// obfuscation) must not be emitted at all: mihomo would reject the config
		// or dial a node without its secret. Skip it and say why, so a node
		// missing from the subscription is explained instead of unexplained.
		if _, representable := clashProxyTypes[t]; !representable {
			logger.Warningf("subscription: clash format cannot represent outbound %q (type %q), skipping it", obMap["tag"], t)
			omitted = append(omitted, fmt.Sprintf("%s (%s)", asString(obMap["tag"]), t))
			continue
		}
		transport, _ := obMap["transport"].(map[string]interface{})
		transportType := asString(transport["type"])
		if transportType == "quic" {
			logger.Warningf("subscription: clash format cannot represent the QUIC transport of outbound %q, skipping it", obMap["tag"])
			omitted = append(omitted, fmt.Sprintf("%s (quic transport)", asString(obMap["tag"])))
			continue
		}

		proxy := make(map[string]interface{})
		proxy["name"] = obMap["tag"]
		proxy["type"] = t

		server, _ := obMap["server"].(string)
		if len(server) > 0 && strings.Contains(server, ":") && !strings.Contains(server, ".") && !(strings.HasPrefix(server, "[") && strings.HasSuffix(server, "]")) {
			server = "'[" + server + "]'"
		}
		proxy["server"] = server

		proxy["port"] = obMap["server_port"]

		switch t {
		case "vmess", "vless", "tuic":
			proxy["uuid"] = obMap["uuid"]
			if t == "vmess" {
				if alterId, ok := obMap["alter_id"].(float64); ok {
					proxy["alterId"] = int(alterId)
				} else {
					proxy["alterId"] = 0
				}
				proxy["cipher"] = "auto"
			}
			if t == "vless" {
				if flow, ok := obMap["flow"].(string); ok {
					proxy["flow"] = flow
				}
			}
			if t == "tuic" {
				proxy["password"] = obMap["password"]
				if congestion_control, ok := obMap["congestion_control"].(string); ok {
					proxy["congestion-controller"] = congestion_control
				}
				if udpRelayMode, ok := obMap["udp_relay_mode"].(string); ok && udpRelayMode != "" {
					proxy["udp-relay-mode"] = udpRelayMode
				}
			}
		case "trojan":
			proxy["password"] = obMap["password"]
		case "socks", "http":
			if t == "socks" {
				proxy["type"] = "socks5"
			}
			proxy["username"] = obMap["username"]
			proxy["password"] = obMap["password"]
		case "hysteria", "hysteria2":
			if _, ok := obMap["up_mbps"].(float64); ok {
				proxy["up"] = obMap["up_mbps"]
			}
			if _, ok := obMap["down_mbps"].(float64); ok {
				proxy["down"] = obMap["down_mbps"]
			}
			if t == "hysteria" {
				proxy["auth-str"] = obMap["auth_str"]
				if obfs, ok := obMap["obfs"].(string); ok {
					proxy["obfs"] = obfs
				}
			} else {
				proxy["password"] = obMap["password"]
				if obfs, ok := obMap["obfs"].(map[string]interface{}); ok {
					proxy["obfs"] = obfs["type"]
					proxy["obfs-password"] = obfs["password"]
				}
			}

			if portLists, ok := obMap["server_ports"].([]interface{}); ok {
				var ports []string
				for _, portList := range portLists {
					portRange, _ := portList.(string)
					ports = append(ports, strings.ReplaceAll(portRange, ":", "-"))
				}
				proxy["ports"] = strings.Join(ports, ",")
			}
		case "anytls":
			proxy["password"] = obMap["password"]
			if tls, ok := obMap["tls"].(map[string]interface{}); ok {
				proxy["sni"] = tls["server_name"]
				proxy["skip-cert-verify"] = tls["insecure"]
			}
		case "shadowsocks":
			proxy["type"] = "ss"
			proxy["cipher"] = obMap["method"]
			proxy["password"] = obMap["password"]
			if network, ok := obMap["network"].(string); ok && network != "tcp" {
				proxy["udp"] = true
			}
			if uot, ok := obMap["udp_over_tcp"].(bool); ok && uot {
				proxy["udp-over-tcp"] = true
			}
		default:
			logger.Error("subscription: clash converter has no field mapping for outbound ", obMap["tag"], " (type ", t, "), skipping it")
			continue
		}

		// TLS params
		tls, isTls := obMap["tls"].(map[string]interface{})
		if isTls {
			tlsEnabled, ok := tls["enabled"].(bool)
			if ok && !tlsEnabled {
				isTls = false
			}
		}
		if isTls {
			proxy["tls"] = asBool(tls["enabled"])

			// ALPN if exists
			if alpn, ok := tls["alpn"].([]interface{}); ok {
				proxy["alpn"] = alpn
			}

			// Add reality if exists
			if reality, ok := tls["reality"].(map[string]interface{}); ok && asBool(reality["enabled"]) {
				reality_opts := make(map[string]interface{})
				if pbk, ok := reality["public_key"].(string); ok {
					reality_opts["public-key"] = pbk
				}
				if sid, ok := reality["short_id"].(string); ok {
					reality_opts["short-id"] = sid
				}
				proxy["reality-opts"] = reality_opts
			}
			if utls, ok := tls["utls"].(map[string]interface{}); ok {
				if enabled, ok := utls["enabled"].(bool); ok && enabled {
					if fp, ok := utls["fingerprint"].(string); ok {
						proxy["client-fingerprint"] = fp
					}
				}
			}
			if sni, ok := tls["server_name"].(string); ok {
				if t == "vless" || t == "vmess" {
					proxy["servername"] = sni
				} else {
					proxy["sni"] = sni
				}
			}
			if insecure, ok := tls["insecure"].(bool); ok && insecure {
				proxy["skip-cert-verify"] = insecure
			}
			// ech outbounds
			if ech, ok := tls["ech"].(map[string]interface{}); ok && asBool(ech["enabled"]) {
				echConfig, ok := ech["config"].([]interface{})
				var echBuilder strings.Builder
				if ok {
					for _, config := range echConfig {
						echBuilder.WriteString(asString(config))
					}
				}
				ech_string := echBuilder.String()
				if ech_string != "" {
					proxy["ech-opts"] = map[string]interface{}{
						"enable": true,
						"config": ech_string,
					}
				}
			}
		}

		// Transport if exist
		if transport != nil {
			switch transportType {
			case "http":
				httpOpts := make(map[string]interface{})
				if path, ok := transport["path"].([]interface{}); ok && len(path) > 0 {
					httpOpts["path"] = path[0]
				} else if path, ok := transport["path"].(string); ok {
					httpOpts["path"] = path
				}
				if host, ok := transport["host"].([]interface{}); ok && len(host) > 0 {
					httpOpts["host"] = host[0]
				}
				if isTls {
					proxy["network"] = "h2"
					proxy["h2-opts"] = httpOpts
				} else {
					proxy["network"] = "http"
					proxy["http-opts"] = map[string]interface{}{"path": []interface{}{httpOpts["path"]}, "host": httpOpts["host"]}
				}
			case "ws", "httpupgrade":
				proxy["network"] = "ws"
				wsOpts := make(map[string]interface{})
				if path, ok := transport["path"].(string); ok {
					wsOpts["path"] = path
				}
				// `transport.headers` is a map of header name to value
				// (mirrors the sing-box outbound shape produced elsewhere
				// in this codebase, e.g. util/linkToJson.go). The previous
				// `[]interface{}` cast always failed silently and dropped
				// the Host header, which broke Mihomo through strict CDNs
				// that require Host on the WS handshake (issue #1126).
				headersMap := make(map[string]interface{})
				if headers, ok := transport["headers"].(map[string]interface{}); ok {
					for k, v := range headers {
						if s, ok := v.(string); ok {
							headersMap[k] = s
						} else if arr, ok := v.([]interface{}); ok && len(arr) > 0 {
							if s, ok := arr[0].(string); ok {
								headersMap[k] = s
							}
						}
					}
				}
				if transportType == "httpupgrade" {
					if host := asString(transport["host"]); host != "" {
						headersMap["Host"] = host
					}
				}
				// Backfill Host from TLS server_name when the inbound
				// did not set an explicit Host header. Strict reverse
				// proxies / CDNs match the upstream by Host, and falling
				// back to the SNI is what other Clash exporters do.
				if _, hasHost := headersMap["Host"]; !hasHost {
					if tlsBlock, ok := obMap["tls"].(map[string]interface{}); ok {
						if sni, ok := tlsBlock["server_name"].(string); ok && sni != "" {
							headersMap["Host"] = sni
						}
					}
				}
				if len(headersMap) > 0 {
					wsOpts["headers"] = headersMap
				}
				if ed, ok := transport["early_data_header_name"].(string); ok {
					wsOpts["early-data-header-name"] = ed
				}
				if transportType == "httpupgrade" {
					wsOpts["v2ray-http-upgrade"] = true
				}
				proxy["ws-opts"] = wsOpts
			case "grpc":
				proxy["network"] = "grpc"
				grpcOpts := make(map[string]interface{})
				if service_name, ok := transport["service_name"].(string); ok {
					grpcOpts["grpc-service-name"] = service_name
				}
				proxy["grpc-opts"] = grpcOpts
			}
		}

		// Multiplex
		if mux, ok := obMap["multiplex"].(map[string]interface{}); ok {
			if enabled, ok := mux["enabled"].(bool); ok && enabled {
				smux := make(map[string]interface{})
				smux["enabled"] = true
				if protocol, ok := mux["protocol"].(string); ok {
					smux["protocol"] = protocol
				}
				if _, ok := mux["max_connections"].(float64); ok {
					smux["max-connections"] = mux["max_connections"]
				}
				if _, ok := mux["min_streams"].(float64); ok {
					smux["min-streams"] = mux["min_streams"]
				}
				if _, ok := mux["max_streams"].(float64); ok {
					smux["max-streams"] = mux["max_streams"]
				}
				if _, ok := mux["padding"].(bool); ok {
					smux["padding"] = mux["padding"]
				}
				if brutal, ok := mux["brutal"].(map[string]interface{}); ok {
					if enabled, ok := brutal["enabled"].(bool); ok && enabled {
						brutalOpts := make(map[string]interface{})
						brutalOpts["enabled"] = true
						if _, ok := brutal["up_mbps"].(float64); ok {
							brutalOpts["up"] = brutal["up_mbps"]
						}
						if _, ok := brutal["down_mbps"].(float64); ok {
							brutalOpts["down"] = brutal["down_mbps"]
						}
						smux["brutal-opts"] = brutalOpts
					}
				}
				proxy["smux"] = smux
			}
		}

		proxies = append(proxies, proxy)
		proxyTags = append(proxyTags, asString(obMap["tag"]))
	}

	var proxyGroups []map[string]interface{}
	err := yaml.Unmarshal([]byte(proxyGroupsConfig), &proxyGroups)
	if err != nil {
		logger.Error(err.Error())
	}

	if len(proxyGroups) < 2 || proxyGroups[0] == nil || proxyGroups[1] == nil {
		return "", common.NewError("clash proxy-groups config must have at least 2 non-nil groups (selector and fallback)")
	}

	proxyGroups[1]["proxies"] = proxyTags
	proxyGroups[0]["proxies"] = append([]string{asString(proxyGroups[1]["name"])}, proxyTags...)

	// Merge proxies and proxy groups if exist
	var output map[string]interface{}
	if err := yaml.Unmarshal([]byte(basicConfig), &output); err != nil {
		return "", err
	}
	if output == nil {
		return "", common.NewError("clash base config must be a YAML map")
	}

	if p, ok := output["proxies"].([]interface{}); ok {
		output["proxies"] = append(p, proxies...)
	} else {
		output["proxies"] = proxies
	}

	if pg, ok := output["proxy-groups"].([]interface{}); ok {
		output["proxy-groups"] = append(pg, proxyGroups[0], proxyGroups[1])
	} else {
		output["proxy-groups"] = proxyGroups
	}

	result, err := yaml.Marshal(output)
	if err != nil {
		return "", err
	}
	if len(omitted) > 0 {
		note := fmt.Sprintf("# This Clash/Mihomo subscription omits %d node(s): the format cannot carry them.\n# %s\n# Use the sing-box or link subscription for these nodes.\n",
			len(omitted), strings.Join(omitted, ", "))
		return note + string(result), nil
	}
	return string(result), nil
}
