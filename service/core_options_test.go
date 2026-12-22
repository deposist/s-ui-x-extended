package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/deposist/s-ui-x-extended/config"
	"github.com/deposist/s-ui-x-extended/core"
	"github.com/deposist/s-ui-x-extended/database"
	"github.com/deposist/s-ui-x-extended/database/model"
)

func TestUpgradeProfilerListenerAndServiceInventory(t *testing.T) {
	initSettingTestDB(t)
	db := database.GetDB()
	rows := []model.Service{
		{Tag: "local", Type: "profiler", Options: json.RawMessage(`{"listen":"127.0.0.1:8964","read_timeout":"10s","write_timeout":"15s"}`)},
		{Tag: "v6", Type: "profiler", Options: json.RawMessage(`{"listen":"[::1]:1234","listen_port":8965,"reuse_addr":true}`)},
		{Tag: "other-ui", Type: "admin-panel", Options: json.RawMessage(`{"listen":"127.0.0.1","listen_port":7999}`)},
		{Tag: "old", Type: "ocm", Options: json.RawMessage(`{"users":[{"name":"archived"}]}`)},
	}
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := database.AdaptToCurrentVersion(); err != nil {
			t.Fatal(err)
		}
	}
	config := NewConfigServiceWithRuntime(NewRuntimeWithCoreProvider(nil))
	all, err := config.ServicesService.GetAll()
	if err != nil || len(*all) != 2 {
		t.Fatalf("active service list after upgrade: %v", err)
	}
	data, err := config.GetConfig("")
	if err != nil {
		t.Fatal(err)
	}
	if err := core.ParseConfig(*data); err != nil {
		t.Fatal(err)
	}
	services := decodedConfigArray(t, *data, "services")
	if len(services) != 2 || strings.Contains(string(*data), "archived") {
		t.Fatal("retired options leaked into active config")
	}
	for _, srv := range services {
		switch srv["tag"] {
		case "local":
			if srv["listen"] != "127.0.0.1" || srv["listen_port"] != float64(8964) || srv["read_timeout"] != nil || srv["write_timeout"] != nil {
				t.Fatalf("incorrect IPv4 migration: %v", srv)
			}
		case "v6":
			if srv["listen"] != "::1" || srv["listen_port"] != float64(8965) || srv["reuse_addr"] != true {
				t.Fatalf("incorrect IPv6 migration: %v", srv)
			}
		default:
			t.Fatal("unexpected service type")
		}
	}
}

func TestCoreOptionsRejectBeforeCommit(t *testing.T) {
	initSettingTestDB(t)
	config := NewConfigServiceWithRuntime(NewRuntimeWithCoreProvider(nil))
	for _, test := range []struct{ section, data string }{
		{"outbounds", `{"type":"direct","tag":"removed-override","override_address":"127.0.0.1","override_port":443}`},
		{"outbounds", `{"type":"call","tag":"missing-platform","join_link":"room"}`},
		{"outbounds", `{"type":"call","tag":"missing-credentials","platform":"blink","join_link":"room"}`},
		{"inbounds", `{"type":"call","tag":"join-only","platform":"bitrix"}`},
		{"inbounds", `{"type":"call","tag":"mode","platform":"blink","mode":"invalid","credentials_path":"test.json"}`},
		{"inbounds", `{"type":"call","tag":"path","platform":"blink","credentials_path":"../test.json"}`},
		{"inbounds", `{"type":"call","tag":"token","platform":"wbstream","cookies":[]}`},
		{"services", `{"type":"profiler","tag":"old-timeout","write_timeout":"10s"}`},
		{"endpoints", `{"type":"wireguard","tag":"bad-port","listen_port":100000}`},
		{"providers", `{"type":"remote","tag":"bad-filter","url":"https://example.org","include":"["}`},
		{"config", `{"dns":{"servers":[{"type":"missing-transport"}]}}`},
		{"config", `{"http_clients":[{"tag":"dup"},{"tag":"dup"}]}`},
	} {
		before, err := config.GetConfig("")
		if err != nil {
			t.Fatal(err)
		}
		action := "new"
		if test.section == "config" {
			action = "set"
		}
		if _, err := config.Save(test.section, action, json.RawMessage(test.data), "", "admin", "example.org"); err == nil {
			t.Fatalf("unexpectedly accepted %s %s", test.section, test.data)
		}
		after, err := config.GetConfig("")
		if err != nil || string(*after) != string(*before) {
			t.Fatalf("rejected %s save changed configuration: %v", test.section, err)
		}
	}
}

func TestCallRuntimeConfigRoundTrip(t *testing.T) {
	initSettingTestDB(t)
	dir := t.TempDir()
	t.Setenv("SUI_DB_FOLDER", dir)
	config := NewConfigServiceWithRuntime(NewRuntimeWithCoreProvider(nil))
	for section, data := range map[string]string{
		"inbounds":  `{"type":"call","tag":"host","platform":"blink","mode":"video+kcp","credentials_path":"host.json","read_buffer":65536,"domain_resolver":{"server":"local","timeout":"2s","disable_optimistic_cache":true}}`,
		"outbounds": `{"type":"call","tag":"guest","platform":"blink","mode":"dc","join_link":"https://example.org/meeting","credentials_path":"guest.json","max_buffered_amount":1024,"cookies":[{"name":"blink_access_token","value":"sample-private-value"}]}`,
	} {
		if _, err := config.Save(section, "new", json.RawMessage(data), "", "admin", "example.org"); err != nil {
			t.Fatalf("save %s: %v", section, err)
		}
	}
	config = NewConfigServiceWithRuntime(NewRuntimeWithCoreProvider(nil))
	raw, err := config.GetConfig("")
	if err != nil {
		t.Fatal(err)
	}
	if err := core.ParseConfig(*raw); err != nil {
		t.Fatal(err)
	}
	for section, tag := range map[string]string{"inbounds": "host", "outbounds": "guest"} {
		found := false
		for _, row := range decodedConfigArray(t, *raw, section) {
			if row["tag"] != tag {
				continue
			}
			found = true
			want := filepath.Join(dir, "call", tag+".json")
			if row["credentials_path"] != want || row["listen_port"] != nil || row["server_port"] != nil {
				t.Fatalf("incorrect %s path or unexpected port", section)
			}
			if tag == "host" && (row["read_buffer"] != float64(65536) || row["domain_resolver"].(map[string]any)["timeout"] != "2s") {
				t.Fatal("inbound dial options lost")
			}
			if tag == "guest" && (row["max_buffered_amount"] != float64(1024) || row["join_link"] == nil) {
				t.Fatal("outbound options lost")
			}
		}
		if !found {
			t.Fatalf("missing %s", section)
		}
	}
	if err := os.Symlink(filepath.Join(dir, "elsewhere"), filepath.Join(dir, "call", "link.json")); err == nil {
		if _, err := callCredentialsPath("link.json"); err == nil {
			t.Fatal("accepted redirected credential file")
		}
	}
	var rows []model.Changes
	if err := database.GetDB().Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	audit, err := json.Marshal(rows)
	if err != nil || strings.Contains(string(audit), "sample-private-value") || strings.Contains(string(audit), "/meeting") {
		t.Fatal("session data exposed in configuration history")
	}
}

func TestManagerUsesDedicatedDatabase(t *testing.T) {
	t.Setenv("SUI_DB_FOLDER", t.TempDir())
	for _, item := range []struct{ driver, dsn, want string }{
		{"sqlite", "fleet.db", filepath.ToSlash(filepath.Join(config.GetDBFolderPath(), "fleet.db"))},
		{"sqlite", "other.db", "other.db"},
		{"sqlite", "file:other.db?cache=shared", "file:other.db?cache=shared"},
		{"postgresql", "service=fleet", "service=fleet"},
		{"sqlite", config.GetDBPath(), ""},
		{"sqlite", "file:" + config.GetDBPath() + "?mode=rw", ""},
	} {
		opts, err := json.Marshal(map[string]any{"database": map[string]string{"driver": item.driver, "dsn": item.dsn}})
		if err != nil {
			t.Fatal(err)
		}
		row := model.Service{Type: "manager", Tag: "control", Options: opts}
		raw, err := serviceCoreJSON(&row)
		if item.want == "" {
			if err == nil {
				t.Fatal("panel database accepted as controller database")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		var cfg controlOptions
		if err := json.Unmarshal(raw, &cfg); err != nil {
			t.Fatal(err)
		}
		if cfg.Database.DSN != item.want || string(row.Options) != string(opts) {
			t.Errorf("runtime DSN %q, want %q with original options preserved", cfg.Database.DSN, item.want)
		}
	}
}

func TestInactiveSnellConfigIsStableAndClosed(t *testing.T) {
	a, b := map[string]any{"psk": "old-shared-key"}, map[string]any{"psk": "old-shared-key"}
	for _, entry := range []map[string]any{a, b} {
		if err := applySnellUsers(entry, nil); err != nil {
			t.Fatal(err)
		}
	}
	if a["psk"] == "old-shared-key" || a["psk"] != b["psk"] {
		t.Fatal("inactive listener must have a stable replacement key")
	}
}
