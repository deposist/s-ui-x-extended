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
