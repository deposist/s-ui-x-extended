package util

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/deposist/s-ui-x-extended/util/common"
)

func GetOutbound(uri string, i int) (*map[string]interface{}, string, error) {
	u, err := url.Parse(uri)
	if err != nil || u == nil {
		return nil, "", common.NewError("Invalid link URL")
	}
	if _, err := url.ParseQuery(u.RawQuery); err != nil {
		return nil, "", err
	}
	switch u.Scheme {
	case "vmess":
		return vmess(u.Host, i)
	case "vless":
		return vless(u, i)
	case "trojan":
		return trojan(u, i)
	case "hy", "hysteria":
		return hy(u, i)
	case "hy2", "hysteria2":
		return hy2(u, i)
	case "anytls":
		return anytls(u, i)
	case "tuic":
		return tuic(u, i)
	case "ss", "shadowsocks":
		return ss(u, i)
	case "socks", "socks5", "socks4", "socks4a":
		return socks(u, i)
	case "http", "https":
		return httpOut(u, i)
	case "naive+https", "naive+quic", "http2":
		return parseNaiveLink(u, i)
	default:
		// Name the scheme: a silently-dropped link is indistinguishable from a
		// link the client never had, and the operator needs to know which of
		// their external links the subscription could not carry.
		return nil, "", common.NewError("Unsupported link format: " + u.Scheme)
	}
}

// socks turns a socks/socks5 link into a SOCKS outbound. The link generator
// emits these for socks inbounds, so the round-trip has to survive.
func socks(u *url.URL, i int) (*map[string]interface{}, string, error) {
	query, _ := url.ParseQuery(u.RawQuery)
	host, port, err := parseURLServer(u, 1080)
	if err != nil {
		return nil, "", err
	}
	version := "5"
	switch u.Scheme {
	case "socks4":
		version = "4"
	case "socks4a":
		version = "4a"
	}
	tag := u.Fragment
	if i > 0 {
		tag = fmt.Sprintf("%d.%s", i, u.Fragment)
	}
	out := map[string]interface{}{
		"type":        "socks",
		"tag":         tag,
		"server":      host,
		"server_port": port,
		"version":     version,
	}
	if username, password, ok := urlUserCredentials(u); ok {
		out["username"] = username
		out["password"] = password
	}
	if security := query.Get("security"); security != "" {
		out["tls"] = getTls(security, &query)
	}
	return &out, tag, nil
}

// httpOut turns an http/https link into an HTTP outbound. The link generator
// emits https links for TLS-enabled http inbounds.
func httpOut(u *url.URL, i int) (*map[string]interface{}, string, error) {
	query, _ := url.ParseQuery(u.RawQuery)
	defaultPort := 80
	if u.Scheme == "https" {
		defaultPort = 443
	}
	host, port, err := parseURLServer(u, defaultPort)
	if err != nil {
		return nil, "", err
	}
	tag := u.Fragment
	if i > 0 {
		tag = fmt.Sprintf("%d.%s", i, u.Fragment)
	}
	out := map[string]interface{}{
		"type":        "http",
		"tag":         tag,
		"server":      host,
		"server_port": port,
	}
	if username, password, ok := urlUserCredentials(u); ok {
		out["username"] = username
		out["password"] = password
	}
	security := query.Get("security")
	if u.Scheme == "https" && security == "" {
		security = "tls"
	}
	if security != "" {
		tls := getTls(security, &query)
		if _, ok := tls["server_name"]; !ok {
			tls["server_name"] = host
		}
		out["tls"] = tls
	}
	return &out, tag, nil
}

// urlUserCredentials returns the userinfo as a username/password pair. A link
// without credentials is valid for socks/http, unlike the protocols that require
// a secret-bearing userinfo.
func urlUserCredentials(u *url.URL) (string, string, bool) {
	if u.User == nil {
		return "", "", false
	}
	username := u.User.Username()
	password, ok := u.User.Password()
	if username == "" && !ok {
		return "", "", false
	}
	return username, password, true
}

func vmess(data string, i int) (*map[string]interface{}, string, error) {
	dataByte, err := B64StrToByte(data)
	if err != nil {
		return nil, "", err
	}
	var dataJson map[string]interface{}
	err = json.Unmarshal(dataByte, &dataJson)
	if err != nil || dataJson == nil {
		if err == nil {
			err = common.NewError("Invalid vmess JSON map")
		}
		return nil, "", err
	}
	port, err := strconv.ParseUint(fmt.Sprint(dataJson["port"]), 10, 16)
	if err != nil || port == 0 {
		return nil, "", common.NewError("Invalid vmess port")
	}
	transport := map[string]interface{}{}
	tp_net, _ := dataJson["net"].(string)
	tp_type, _ := dataJson["type"].(string)
	tp_host, _ := dataJson["host"].(string)
	tp_path, _ := dataJson["path"].(string)
	switch strings.ToLower(tp_net) {
	case "tcp", "":
		if tp_type == "http" {
			transport["type"] = tp_type
			if len(tp_host) > 0 {
				transport["host"] = strings.Split(tp_host, ",")
			}
			transport["path"] = tp_path
		}
	case "http", "h2":
		transport["type"] = "http"
		if len(tp_host) > 0 {
			transport["host"] = strings.Split(tp_host, ",")
		}
		transport["path"] = tp_path
	case "ws":
		transport["type"] = tp_net
		transport["path"] = tp_path
		transport["early_data_header_name"] = "Sec-WebSocket-Protocol"
		if len(tp_host) > 0 {
			transport["headers"] = map[string]interface{}{
				"Host": tp_host,
			}
		}
	case "quic":
		transport["type"] = tp_net
	case "grpc":
		transport["type"] = tp_net
		transport["service_name"] = tp_path
	case "httpupgrade":
		transport["type"] = tp_net
		transport["path"] = tp_path
		transport["host"] = tp_host
	default:
		return nil, "", common.NewError("Invalid vmess")
	}
	tls := map[string]interface{}{}
	vmess_tls, _ := dataJson["tls"].(string)
	if vmess_tls == "tls" {
		tls["enabled"] = true
		tls_sni, _ := dataJson["sni"].(string)
		tls_alpn, _ := dataJson["alpn"].(string)
		tls_insecure := false
		switch value := dataJson["allowInsecure"].(type) {
		case bool:
			tls_insecure = value
		case float64:
			tls_insecure = value == 1
		case string:
			tls_insecure = value == "1" || value == "true"
		}
		tls_fp, _ := dataJson["fp"].(string)
		if len(tls_sni) > 0 {
			tls["server_name"] = tls_sni
		}
		if len(tls_alpn) > 0 {
			tls["alpn"] = strings.Split(tls_alpn, ",")
		}
		if tls_insecure {
			tls["insecure"] = true
		}
		if len(tls_fp) > 0 {
			tls["utls"] = map[string]interface{}{
				"enabled":     true,
				"fingerprint": tls_fp,
			}
		}
	}
	tag, _ := dataJson["ps"].(string)
	if i > 0 {
		tag = fmt.Sprintf("%d.%s", i, tag)
	}
	alter_id := 0
	if aid, ok := dataJson["aid"].(float64); ok {
		alter_id = int(aid)
	}
	vmess := map[string]interface{}{
		"type":        "vmess",
		"tag":         tag,
		"server":      dataJson["add"],
		"server_port": int(port),
		"uuid":        dataJson["id"],
		"security":    "auto",
		"alter_id":    alter_id,
		"tls":         tls,
	}
	if len(transport) > 0 {
		vmess["transport"] = transport
	}
	return &vmess, tag, err
}

func parseURLServer(u *url.URL, defaultPort int) (string, int, error) {
	host := u.Hostname()
	if host == "" {
		return "", 0, common.NewError("Invalid link host")
	}
	port := defaultPort
	portStr := u.Port()
	if portStr == "" {
		if strings.HasSuffix(u.Host, ":") {
			return "", 0, common.NewError("Invalid link port")
		}
		return host, port, nil
	}
	n, err := strconv.ParseUint(portStr, 10, 16)
	if err != nil || n == 0 {
		return "", 0, common.NewError("Invalid link port")
	}
	return host, int(n), nil
}

func requireURLUser(u *url.URL) (*url.Userinfo, error) {
	if u.User == nil || u.User.Username() == "" {
		return nil, common.NewError("Invalid link userinfo")
	}
	return u.User, nil
}

func vless(u *url.URL, i int) (*map[string]interface{}, string, error) {
	query, _ := url.ParseQuery(u.RawQuery)
	security := query.Get("security")
	defaultPort := 80
	if security == "tls" || security == "reality" {
		defaultPort = 443
	}
	host, port, err := parseURLServer(u, defaultPort)
	if err != nil {
		return nil, "", err
	}
	userinfo, err := requireURLUser(u)
	if err != nil {
		return nil, "", err
	}
	tp_type := query.Get("type")
	tag := u.Fragment
	if i > 0 {
		tag = fmt.Sprintf("%d.%s", i, u.Fragment)
	}
	vless := map[string]interface{}{
		"type":        "vless",
		"tag":         tag,
		"server":      host,
		"server_port": port,
		"uuid":        userinfo.Username(),
		"flow":        query.Get("flow"),
		"tls":         getTls(security, &query),
	}
	if transport := getTransport(tp_type, &query); len(transport) > 0 {
		vless["transport"] = transport
	}
	return &vless, tag, nil
}

func trojan(u *url.URL, i int) (*map[string]interface{}, string, error) {
	query, _ := url.ParseQuery(u.RawQuery)
	security := query.Get("security")
	defaultPort := 80
	if security == "tls" || security == "reality" {
		defaultPort = 443
	}
	host, port, err := parseURLServer(u, defaultPort)
	if err != nil {
		return nil, "", err
	}
	userinfo, err := requireURLUser(u)
	if err != nil {
		return nil, "", err
	}
	tp_type := query.Get("type")
	tag := u.Fragment
	if i > 0 {
		tag = fmt.Sprintf("%d.%s", i, u.Fragment)
	}
	trojan := map[string]interface{}{
		"type":        "trojan",
		"tag":         tag,
		"server":      host,
		"server_port": port,
		"password":    userinfo.Username(),
		"tls":         getTls(security, &query),
	}
	if transport := getTransport(tp_type, &query); len(transport) > 0 {
		trojan["transport"] = transport
	}
	return &trojan, tag, nil
}

func hy(u *url.URL, i int) (*map[string]interface{}, string, error) {
	query, _ := url.ParseQuery(u.RawQuery)
	host, port, err := parseURLServer(u, 443)
	if err != nil {
		return nil, "", err
	}

	security := query.Get("security")
	if len(security) == 0 {
		security = "tls"
	}

	tag := u.Fragment
	if i > 0 {
		tag = fmt.Sprintf("%d.%s", i, u.Fragment)
	}
	hy := map[string]interface{}{
		"type":        "hysteria",
		"tag":         tag,
		"server":      host,
		"server_port": port,
		"obfs":        query.Get("obfsParam"),
		"auth_str":    query.Get("auth"),
		"tls":         getTls(security, &query),
	}
	down, _ := strconv.Atoi(query.Get("downmbps"))
	up, _ := strconv.Atoi(query.Get("upmbps"))
	recv_window_conn, _ := strconv.Atoi(query.Get("recv_window_conn"))
	recv_window, _ := strconv.Atoi(query.Get("recv_window"))
	if down > 0 {
		hy["down_mbps"] = down
	}
	if up > 0 {
		hy["up_mbps"] = up
	}
	if recv_window_conn > 0 {
		hy["connection_receive_window"] = recv_window_conn
	}
	if recv_window > 0 {
		hy["stream_receive_window"] = recv_window
	}
	return &hy, tag, nil
}

func hy2(u *url.URL, i int) (*map[string]interface{}, string, error) {
	query, _ := url.ParseQuery(u.RawQuery)
	host, port, err := parseURLServer(u, 443)
	if err != nil {
		return nil, "", err
	}
	userinfo, err := requireURLUser(u)
	if err != nil {
		return nil, "", err
	}

	security := query.Get("security")
	if len(security) == 0 {
		security = "tls"
	}

	tag := u.Fragment
	if i > 0 {
		tag = fmt.Sprintf("%d.%s", i, u.Fragment)
	}
	hy2 := map[string]interface{}{
		"type":        "hysteria2",
		"tag":         tag,
		"server":      host,
		"server_port": port,
		"password":    userinfo.Username(),
		"tls":         getTls(security, &query),
	}
	down, _ := strconv.Atoi(query.Get("downmbps"))
	up, _ := strconv.Atoi(query.Get("upmbps"))
	obfs := query.Get("obfs")
	mport := strings.ReplaceAll(query.Get("mport"), "-", ":")
	fastopen := query.Get("fastopen")
	if down > 0 {
		hy2["down_mbps"] = down
	}
	if up > 0 {
		hy2["up_mbps"] = up
	}
	if obfs == "salamander" {
		hy2["obfs"] = map[string]interface{}{
			"type":     "salamander",
			"password": query.Get("obfs-password"),
		}
	}
	if len(mport) > 0 {
		hy2["server_ports"] = strings.Split(mport, ",")
	}
	if fastopen == "1" || fastopen == "true" {
		hy2["fastopen"] = true
	}
	return &hy2, tag, nil
}

func anytls(u *url.URL, i int) (*map[string]interface{}, string, error) {
	query, _ := url.ParseQuery(u.RawQuery)
	host, port, err := parseURLServer(u, 443)
	if err != nil {
		return nil, "", err
	}
	userinfo, err := requireURLUser(u)
	if err != nil {
		return nil, "", err
	}

	security := query.Get("security")
	if len(security) == 0 {
		security = "tls"
	}

	tag := u.Fragment
	if i > 0 {
		tag = fmt.Sprintf("%d.%s", i, u.Fragment)
	}
	anytls := map[string]interface{}{
		"type":        "anytls",
		"tag":         tag,
		"server":      host,
		"server_port": port,
		"password":    userinfo.Username(),
		"tls":         getTls(security, &query),
	}
	return &anytls, tag, nil
}

func tuic(u *url.URL, i int) (*map[string]interface{}, string, error) {
	query, _ := url.ParseQuery(u.RawQuery)
	host, port, err := parseURLServer(u, 443)
	if err != nil {
		return nil, "", err
	}
	userinfo, err := requireURLUser(u)
	if err != nil {
		return nil, "", err
	}

	security := query.Get("security")
	if len(security) == 0 {
		security = "tls"
	}

	tag := u.Fragment
	if i > 0 {
		tag = fmt.Sprintf("%d.%s", i, u.Fragment)
	}
	password, _ := userinfo.Password()
	tuic := map[string]interface{}{
		"type":               "tuic",
		"tag":                tag,
		"server":             host,
		"server_port":        port,
		"uuid":               userinfo.Username(),
		"password":           password,
		"congestion_control": query.Get("congestion_control"),
		"udp_relay_mode":     query.Get("udp_relay_mode"),
		"tls":                getTls(security, &query),
	}
	return &tuic, tag, nil
}

func ss(u *url.URL, i int) (*map[string]interface{}, string, error) {
	query, _ := url.ParseQuery(u.RawQuery)
	host, port, err := parseURLServer(u, 443)
	if err != nil {
		return nil, "", err
	}
	userinfo, err := requireURLUser(u)
	if err != nil {
		return nil, "", err
	}
	method := userinfo.Username()
	password, ok := userinfo.Password()
	if !ok {
		decrypted := StrOrBase64Encoded(method)
		decrypted_arr := strings.Split(decrypted, ":")
		if len(decrypted_arr) > 1 {
			method = decrypted_arr[0]
			password = strings.Join(decrypted_arr[1:], ":")
		} else {
			return nil, "", common.NewError("Unsupported shadowsocks")
		}
	}

	tag := u.Fragment
	if i > 0 {
		tag = fmt.Sprintf("%d.%s", i, u.Fragment)
	}
	ss := map[string]interface{}{
		"type":        "shadowsocks",
		"tag":         tag,
		"server":      host,
		"server_port": port,
		"method":      method,
		"password":    password,
	}

	v2ray_type := query.Get("type")
	if len(v2ray_type) > 0 {
		pl_arr := []string{}
		host_header := query.Get("host")
		if query.Get("security") == "tls" {
			pl_arr = append(pl_arr, "tls")
		}
		if v2ray_type == "quic" {
			pl_arr = append(pl_arr, "mode=quic")
		}
		if len(host_header) > 0 {
			pl_arr = append(pl_arr, "host="+host_header)
		}
		ss["plugin"] = "v2ray-plugin"
		ss["plugin_opts"] = strings.Join(pl_arr, ";")
	}
	plugin := query.Get("plugin")
	if len(plugin) > 0 {
		pl_arr := strings.Split(plugin, ";")
		if len(pl_arr) > 0 {
			ss["plugin"] = pl_arr[0]
			ss["plugin_opts"] = strings.Join(pl_arr[1:], ";")
		}
	}
	return &ss, tag, nil
}

func parseNaiveLink(u *url.URL, i int) (*map[string]interface{}, string, error) {
	var host, username, password string
	var port int

	switch u.Scheme {
	case "http2":
		decoded := StrOrBase64Encoded(u.Hostname())
		idx := strings.Index(decoded, "@")
		if idx == -1 {
			return nil, "", common.NewError("Invalid naive link (http2)")
		}
		userInfo := decoded[:idx]
		hostPort := decoded[idx+1:]
		if idx2 := strings.Index(userInfo, ":"); idx2 != -1 {
			username = userInfo[:idx2]
			password = userInfo[idx2+1:]
		} else {
			username = userInfo
		}
		if username == "" {
			return nil, "", common.NewError("Invalid naive link userinfo")
		}
		hostURL := &url.URL{Host: hostPort}
		var err error
		host, port, err = parseURLServer(hostURL, 443)
		if err != nil {
			return nil, "", err
		}
	case "naive+https", "naive+quic":
		userinfo, err := requireURLUser(u)
		if err != nil {
			return nil, "", err
		}
		host, port, err = parseURLServer(u, 443)
		if err != nil {
			return nil, "", err
		}
		username = userinfo.Username()
		password, _ = userinfo.Password()
	default:
		return nil, "", common.NewError("Unsupported naive scheme")
	}

	tag := u.Fragment
	if i > 0 {
		tag = fmt.Sprintf("%d.%s", i, u.Fragment)
	}
	if tag == "" {
		tag = fmt.Sprintf("naive-%d", i)
	}

	naive := map[string]interface{}{
		"type":        "naive",
		"tag":         tag,
		"server":      host,
		"server_port": port,
		"username":    username,
		"password":    password,
		"tls":         map[string]interface{}{"enabled": true},
	}

	query := u.Query()
	if peer := query.Get("peer"); peer != "" {
		if tls, ok := naive["tls"].(map[string]interface{}); ok {
			tls["server_name"] = peer
		}
	}
	if insecure := query.Get("insecure"); insecure == "1" || insecure == "true" {
		if tls, ok := naive["tls"].(map[string]interface{}); ok {
			tls["insecure"] = true
		}
	}
	if alpn := query.Get("alpn"); alpn != "" {
		if tls, ok := naive["tls"].(map[string]interface{}); ok {
			tls["alpn"] = strings.Split(alpn, ",")
		}
	}
	if u.Scheme == "naive+quic" {
		naive["quic"] = true
	}

	return &naive, tag, nil
}

func getTransport(tp_type string, q *url.Values) map[string]interface{} {
	transport := map[string]interface{}{}
	tp_host := q.Get("host")
	tp_path := q.Get("path")
	switch strings.ToLower(tp_type) {
	case "tcp", "":
		if q.Get("headerType") == "http" {
			transport["type"] = "http"
			if len(tp_host) > 0 {
				transport["host"] = strings.Split(tp_host, ",")
			}
			transport["path"] = tp_path
		}
	case "http", "h2":
		transport["type"] = "http"
		if len(tp_host) > 0 {
			transport["host"] = strings.Split(tp_host, ",")
		}
		transport["path"] = tp_path
	case "ws":
		transport["type"] = "ws"
		transport["path"] = tp_path
		if len(tp_host) > 0 {
			transport["headers"] = map[string]interface{}{
				"Host": tp_host,
			}
		}
	case "quic":
		transport["type"] = "quic"
	case "grpc":
		transport["type"] = "grpc"
		transport["service_name"] = q.Get("serviceName")
	case "httpupgrade":
		transport["type"] = "httpupgrade"
		transport["path"] = tp_path
		transport["host"] = tp_host
	}
	return transport
}

func getTls(security string, q *url.Values) map[string]interface{} {
	tls := map[string]interface{}{}
	tls_fp := q.Get("fp")
	tls_sni := q.Get("sni")
	tls_allow_insecure := q.Get("allowInsecure")
	tls_insecure := q.Get("insecure")
	tls_alpn := q.Get("alpn")
	tls_ech := q.Get("ech")
	disable_sni := q.Get("disable_sni")
	switch security {
	case "tls":
		tls["enabled"] = true
	case "reality":
		tls["enabled"] = true
		tls["reality"] = map[string]interface{}{
			"enabled":    true,
			"public_key": q.Get("pbk"),
			"short_id":   q.Get("sid"),
		}
	}
	if len(tls_sni) > 0 {
		tls["server_name"] = tls_sni
	}
	if len(tls_alpn) > 0 {
		tls["alpn"] = strings.Split(tls_alpn, ",")
	}
	if tls_insecure == "1" || tls_insecure == "true" || tls_allow_insecure == "1" || tls_allow_insecure == "true" {
		tls["insecure"] = true
	}
	if len(tls_fp) > 0 {
		tls["utls"] = map[string]interface{}{
			"enabled":     true,
			"fingerprint": tls_fp,
		}
	}
	if len(tls_ech) > 0 {
		tls["ech"] = map[string]interface{}{
			"enabled": true,
			"config": []string{
				tls_ech,
			},
		}
	}
	if disable_sni == "1" || disable_sni == "true" {
		tls["disable_sni"] = true
	}
	return tls
}
