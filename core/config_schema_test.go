package core

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/deposist/s-ui-x-extended/core/capabilities"
)

func TestConfigSchemaAvailableServices(t *testing.T) {
	raw, err := ConfigSchema()
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Defs map[string]json.RawMessage `json:"$defs"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	types := map[string]bool{}
	var visit func(json.RawMessage)
	visit = func(data json.RawMessage) {
		var part struct {
			OneOf      []json.RawMessage `json:"oneOf"`
			Properties struct {
				Type struct {
					Const string `json:"const"`
				} `json:"type"`
			} `json:"properties"`
		}
		if err := json.Unmarshal(data, &part); err != nil {
			t.Fatal(err)
		}
		if tag := part.Properties.Type.Const; tag != "" {
			types[tag] = true
		}
		for _, child := range part.OneOf {
			visit(child)
		}
	}
	visit(doc.Defs["Service"])
	for _, forbidden := range []string{"admin-panel", "ccm", "ocm"} {
		if types[forbidden] {
			t.Errorf("unexpected service %q in S-UI", forbidden)
		}
	}
	for _, row := range capabilities.BuildAPIView().Services {
		if types[row.Type] != row.Available {
			t.Errorf("service %q in schema = %t, available = %t", row.Type, types[row.Type], row.Available)
		}
		delete(types, row.Type)
	}
	for tag := range types {
		t.Errorf("unlisted service %q", tag)
	}
}

func TestConfigSchemaFieldHelp(t *testing.T) {
	raw, err := ConfigSchema()
	if err != nil {
		t.Fatal(err)
	}
	help, err := os.ReadFile("../frontend/src/components/coreOptions/help.json")
	if err != nil {
		t.Fatal(err)
	}
	var catalog map[string][]string
	var doc any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(help, &catalog); err != nil {
		t.Fatal(err)
	}
	checked := map[string]bool{"$schema": true}
	var walk func(any)
	walk = func(node any) {
		switch v := node.(type) {
		case map[string]any:
			props, _ := v["properties"].(map[string]any)
			for k := range props {
				if checked[k] {
					continue
				}
				checked[k] = true
				terms := catalog[k]
				if len(terms) != 4 {
					t.Errorf("missing field help for %s", k)
					continue
				}
				for _, term := range terms {
					if strings.TrimSpace(term) == "" {
						t.Errorf("empty field help for %s", k)
						break
					}
				}
			}
			for _, child := range v {
				walk(child)
			}
		case []any:
			for _, child := range v {
				walk(child)
			}
		}
	}
	walk(doc)
}

func TestConfigSchemaOmitsInactiveVPNOptions(t *testing.T) {
	raw, err := ConfigSchema()
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Defs map[string]struct {
			Variants []struct {
				Properties map[string]json.RawMessage `json:"properties"`
			} `json:"oneOf"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, entry := range doc.Defs["Endpoint"].Variants {
		props := entry.Properties
		var kind struct {
			Const string `json:"const"`
		}
		if err := json.Unmarshal(props["type"], &kind); err != nil {
			t.Fatal(err)
		}
		switch kind.Const {
		case "vpn-client", "vpn-server":
			if props["pool_size"] != nil || props["reconnect_delay"] != nil || props["reject_delay"] != nil {
				t.Errorf("unused %s settings offered", kind.Const)
			}
		case "openvpn-client":
			if props["reconnect_delay"] == nil {
				t.Error("OpenVPN reconnect delay missing")
			}
		}
	}
}

func TestConfigSchemaUsesCurrentMemoryAndDNSControls(t *testing.T) {
	raw, err := ConfigSchema()
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Defs map[string]struct {
			Properties map[string]json.RawMessage `json:"properties"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ block, removed, current string }{
		{"DebugOptions", "oom_killer", "memory_limit"},
		{"CacheFileOptions", "rdrc_timeout", "store_dns"},
	} {
		fields := doc.Defs[tc.block].Properties
		if fields[tc.removed] != nil || fields[tc.current] == nil {
			t.Errorf("%s must offer %s and omit %s", tc.block, tc.current, tc.removed)
		}
	}
}

func TestConfigSchemaTransportOptions(t *testing.T) {
	raw, err := ConfigSchema()
	if err != nil {
		t.Fatal(err)
	}
	type field struct {
		Properties map[string]json.RawMessage `json:"properties"`
	}
	var doc struct {
		Defs map[string]struct {
			Variants []field `json:"oneOf"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	variants := map[string]field{}
	for _, v := range doc.Defs["V2RayTransport"].Variants {
		var kind struct {
			Name string `json:"const"`
		}
		if err := json.Unmarshal(v.Properties["type"], &kind); err != nil {
			t.Fatal(err)
		}
		if _, exists := variants[kind.Name]; exists {
			t.Errorf("duplicate transport %q", kind.Name)
		}
		variants[kind.Name] = v
	}
	for _, kind := range []string{"http", "ws", "httpupgrade", "grpc", "quic", "xhttp", "mkcp"} {
		if _, ok := variants[kind]; !ok {
			t.Errorf("missing transport %q", kind)
		}
	}
	if len(variants["quic"].Properties) != 1 || variants["mkcp"].Properties["tti"] == nil {
		t.Fatal("QUIC should only expose its type and mKCP should expose its own fields")
	}
	xhttp := variants["xhttp"].Properties
	for _, name := range []string{"x_padding_bytes", "session_id_length", "session_id_table", "congestion_controller"} {
		if xhttp[name] == nil {
			t.Errorf("missing XHTTP setting %s", name)
		}
	}
	var download, xmux field
	if err := json.Unmarshal(xhttp["download"], &download); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(download.Properties["xmux"], &xmux); err != nil {
		t.Fatal(err)
	}
	if download.Properties["tls"] == nil || download.Properties["server_port"] == nil || xmux.Properties["max_concurrency"] == nil {
		t.Fatal("incomplete XHTTP download settings")
	}
	if xhttp["cwnd"] != nil || xhttp["domain_strategy"] != nil || download.Properties["session_id_table"] != nil {
		t.Fatal("inactive XHTTP options offered")
	}
}

func TestExtendedTransportProfiles(t *testing.T) {
	for _, transport := range []string{
		`{"type":"xhttp","mode":"auto","session_id_table":"Base62","session_id_length":"16-24","congestion_controller":"reno","x_padding_bytes":"100-1000"}`,
		`{"type":"xhttp","x_padding_bytes":100,"download":{"server":"example.org","server_port":443,"x_padding_bytes":"100-200","xmux":{"max_concurrency":"16-32"}}}`,
		`{"type":"mkcp","mtu":1350,"tti":50,"header_type":"none"}`,
	} {
		config := `{"outbounds":[{"type":"vless","tag":"test","server":"example.org","server_port":443,"uuid":"97e94ed2-3596-4674-91c4-052c7fb537fe","transport":` + transport + `}]}`
		if err := ValidateConfig([]byte(config)); err != nil {
			t.Errorf("transport %s: %v", transport, err)
		}
	}
}
