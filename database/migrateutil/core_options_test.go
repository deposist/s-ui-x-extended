package migrateutil

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/deposist/s-ui-x-extended/database/model"
)

func TestMigrateCoreOptions(t *testing.T) {
	db := openLegacyInboundMigrationTestDB(t)
	if err := db.AutoMigrate(&model.Inbound{}, &model.Outbound{}, &model.Endpoint{}, &model.Setting{}); err != nil {
		t.Fatal(err)
	}
	config := model.Setting{Key: "config", Value: `{"route":{"rules":[
 {"action":"direct","domain":"one.example","bind_interface":"eth0","network_type":["wifi"]},
 {"action":"direct","domain":"two.example","bind_interface":"eth0"},
 {"action":"direct","port":443},
 {"action":"reject","domain":"other.example"}],
 "rule_set":[{"type":"remote","tag":"a","download_detour":"vpn"},{"type":"remote","tag":"b","http_client":"named","download_detour":"vpn"}]},
 "unrelated":9007199254740993}`}
	in := model.Inbound{Type: "hysteria", Tag: "h", Options: json.RawMessage(`{"recv_window_client":101,"recv_window_conn":103,"max_conn_client":8,"disable_mtu_discovery":true,"disable_path_mtu_discovery":false}`), OutJson: json.RawMessage(`{"recv_window":105,"stream_receive_window":106}`)}
	out := model.Outbound{Type: "hysteria", Tag: "direct", Options: json.RawMessage(`{"recv_window":104,"recv_window_conn":102}`)}
	tun := model.Inbound{Type: "tun", Tag: "t", Options: json.RawMessage(`{"endpoint_independent_nat":true,"gso":true,"mtu":1450}`)}
	for _, row := range []any{&config, &in, &out, &tun, &model.Endpoint{Type: "wireguard", Tag: "direct-2"}, &model.Outbound{Tag: "plain", Type: "direct", Options: json.RawMessage(`{}`)}} {
		if err := db.Create(row).Error; err != nil {
			t.Fatal(err)
		}
	}
	var stored string
	for i := 0; i < 2; i++ {
		if err := MigrateCoreOptions(db); err != nil {
			t.Fatal(err)
		}
		for _, row := range []any{&config, &in, &out, &tun} {
			if err := db.First(row).Error; err != nil {
				t.Fatal(err)
			}
		}
		if i > 0 && stored != config.Value {
			t.Fatal("second migration changed configuration")
		}
		stored = config.Value
	}
	if !strings.Contains(stored, "9007199254740993") || strings.Contains(stored, "download_detour") {
		t.Fatal(stored)
	}
	var data struct {
		Route struct {
			Rules []map[string]any `json:"rules"`
			Sets  []map[string]any `json:"rule_set"`
		} `json:"route"`
	}
	if err := json.Unmarshal([]byte(stored), &data); err != nil {
		t.Fatal(err)
	}
	rules, sets := data.Route.Rules, data.Route.Sets
	if len(rules) != 4 || rules[0]["action"] != "route" || rules[0]["outbound"] != "direct-3" || rules[0]["network_type"] == nil || rules[0]["bind_interface"] != nil || rules[1]["outbound"] != "direct-3" || rules[2]["outbound"] != "plain" || rules[3]["action"] != "reject" {
		t.Fatal(stored)
	}
	if len(sets) != 2 || !reflect.DeepEqual(sets[0]["http_client"], map[string]any{"detour": "vpn"}) || sets[1]["http_client"] != "named" {
		t.Fatal(stored)
	}
	var rows []model.Outbound
	if err := db.Order("id").Find(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 || rows[2].Type != "direct" || string(rows[2].Options) != `{"bind_interface":"eth0"}` {
		t.Fatalf("unexpected exits: %+v", rows)
	}
	if string(in.Options) != `{"connection_receive_window":103,"disable_path_mtu_discovery":false,"max_concurrent_streams":8,"stream_receive_window":101}` || string(in.OutJson) != `{"stream_receive_window":106}` || string(out.Options) != `{"connection_receive_window":102,"stream_receive_window":104}` || string(tun.Options) != `{"mtu":1450}` {
		t.Fatalf("inbound %s subscription %s outbound %s tun %s", in.Options, in.OutJson, out.Options, tun.Options)
	}
}

func TestMigrateCoreOptionsRollback(t *testing.T) {
	db := openLegacyInboundMigrationTestDB(t)
	if err := db.AutoMigrate(&model.Outbound{}, &model.Setting{}); err != nil {
		t.Fatal(err)
	}
	original := `{"route":{"rules":[{"action":"direct"}]}}`
	if err := db.Create(&model.Setting{Key: "config", Value: original}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE TRIGGER prevent_write BEFORE UPDATE ON settings BEGIN SELECT RAISE(ABORT, 'write failed'); END").Error; err != nil {
		t.Fatal(err)
	}
	if err := MigrateCoreOptions(db); err == nil {
		t.Fatal("expected update failure")
	}
	var count int64
	if err := db.Model(&model.Outbound{}).Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("rollback left %d outbound(s), %v", count, err)
	}
	var setting model.Setting
	if err := db.First(&setting).Error; err != nil || setting.Value != original {
		t.Fatal("failed migration changed the rule")
	}
}
