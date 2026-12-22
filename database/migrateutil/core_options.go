package migrateutil

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/deposist/s-ui-x-extended/database/model"
	"gorm.io/gorm"
)

// MigrateCoreOptions updates the saved configuration and its referenced
// outbounds together. Reopening the same database must not add another exit.
func MigrateCoreOptions(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		if err := migrateTransportOptions(tx); err != nil {
			return err
		}
		if !tx.Migrator().HasTable(&model.Setting{}) {
			return nil
		}
		var settings []model.Setting
		if err := tx.Where("key = ?", "config").Find(&settings).Error; err != nil {
			return err
		}
		for _, setting := range settings {
			raw := []byte(setting.Value)
			if !bytes.Contains(raw, []byte(`"direct"`)) && !bytes.Contains(raw, []byte(`"download_detour"`)) {
				continue
			}
			var config map[string]any
			decoder := json.NewDecoder(bytes.NewReader(raw))
			decoder.UseNumber()
			if !json.Valid(raw) {
				return fmt.Errorf("invalid saved core configuration")
			}
			if err := decoder.Decode(&config); err != nil {
				return err
			}
			route, _ := config["route"].(map[string]any)
			changed := false
			sets, _ := route["rule_set"].([]any)
			for _, item := range sets {
				rs, _ := item.(map[string]any)
				if rs["type"] != "remote" {
					continue
				}
				detour, ok := rs["download_detour"].(string)
				if !ok {
					continue
				}
				if detour != "" && rs["http_client"] == nil {
					rs["http_client"] = map[string]any{"detour": detour}
				}
				delete(rs, "download_detour")
				changed = true
			}
			rules, _ := route["rules"].([]any)
			var exits *directExits
			for _, item := range rules {
				rule, _ := item.(map[string]any)
				if rule["action"] != "direct" {
					continue
				}
				if exits == nil {
					var err error
					exits, err = loadDirectExits(tx)
					if err != nil {
						return err
					}
				}
				// The old form stored dialing options on the action. Network type
				// belongs to the condition in current route rules. Keep that filter.
				options := map[string]any{}
				for _, name := range []string{
					"detour", "bind_interface", "inet4_bind_address", "inet6_bind_address",
					"bind_address_no_port", "protect_path", "routing_mark", "reuse_addr", "netns",
					"connect_timeout", "tcp_fast_open", "tcp_multi_path", "disable_tcp_keep_alive",
					"tcp_keep_alive", "tcp_keep_alive_interval", "udp_fragment", "domain_resolver",
					"fallback_network_type", "domain_strategy", "network_strategy", "fallback_delay",
				} {
					if v, ok := rule[name]; ok {
						options[name] = v
						delete(rule, name)
					}
				}
				tag, err := exits.ensure(tx, options)
				if err != nil {
					return err
				}
				rule["action"] = "route"
				rule["outbound"] = tag
				changed = true
			}
			if changed {
				encoded, err := json.Marshal(config)
				if err != nil {
					return err
				}
				if err := tx.Model(&setting).Update("value", string(encoded)).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

type directExits struct {
	used      map[string]bool
	byOptions map[string]string
}

func loadDirectExits(tx *gorm.DB) (*directExits, error) {
	exits := &directExits{used: map[string]bool{}, byOptions: map[string]string{}}
	if tx.Migrator().HasTable(&model.Endpoint{}) {
		var tags []string
		if err := tx.Model(&model.Endpoint{}).Pluck("tag", &tags).Error; err != nil {
			return nil, err
		}
		for _, tag := range tags {
			exits.used[tag] = true
		}
	}
	var rows []model.Outbound
	if err := tx.Order("id").Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		exits.used[row.Tag] = true
		if row.Type != "direct" || row.Tag == "" {
			continue
		}
		var options map[string]json.RawMessage
		if len(row.Options) > 0 && json.Unmarshal(row.Options, &options) != nil {
			continue
		}
		if options == nil {
			options = map[string]json.RawMessage{}
		}
		key, err := json.Marshal(options)
		if err != nil {
			return nil, err
		}
		if exits.byOptions[string(key)] == "" || row.Tag == "direct" {
			exits.byOptions[string(key)] = row.Tag
		}
	}
	return exits, nil
}

func (exits *directExits) ensure(tx *gorm.DB, options map[string]any) (string, error) {
	raw, err := json.Marshal(options)
	if err != nil {
		return "", err
	}
	if tag := exits.byOptions[string(raw)]; tag != "" {
		return tag, nil
	}
	tag := "direct"
	for n := 2; exits.used[tag]; n++ {
		tag = fmt.Sprintf("direct-%d", n)
	}
	row := model.Outbound{Type: "direct", Tag: tag, Options: raw}
	if err := tx.Create(&row).Error; err != nil {
		return "", err
	}
	exits.used[tag] = true
	exits.byOptions[string(raw)] = tag
	return tag, nil
}

func migrateTransportOptions(tx *gorm.DB) error {
	if tx.Migrator().HasTable(&model.Inbound{}) {
		var entries []model.Inbound
		if err := tx.Where("type IN ?", []string{"hysteria", "tun"}).Find(&entries).Error; err != nil {
			return err
		}
		for _, entry := range entries {
			if err := updateTransport(tx, &entry, entry.Type, "options", entry.Options, true); err != nil {
				return err
			}
			if entry.Type == "hysteria" {
				if err := updateTransport(tx, &entry, entry.Type, "out_json", entry.OutJson, false); err != nil {
					return err
				}
			}
		}
	}
	if tx.Migrator().HasTable(&model.Outbound{}) {
		var entries []model.Outbound
		if err := tx.Where("type = ?", "hysteria").Find(&entries).Error; err != nil {
			return err
		}
		for _, entry := range entries {
			if err := updateTransport(tx, &entry, entry.Type, "options", entry.Options, false); err != nil {
				return err
			}
		}
	}
	return nil
}

func updateTransport(tx *gorm.DB, row any, kind, column string, raw json.RawMessage, inbound bool) error {
	if len(raw) == 0 {
		return nil
	}
	var opts map[string]json.RawMessage
	if err := json.Unmarshal(raw, &opts); err != nil {
		return fmt.Errorf("read %s %s: %w", kind, column, err)
	}
	replacements := map[string]string{"endpoint_independent_nat": "", "gso": ""}
	if kind == "hysteria" {
		replacements = map[string]string{"recv_window_conn": "connection_receive_window", "disable_mtu_discovery": "disable_path_mtu_discovery"}
		if inbound {
			replacements["recv_window_client"] = "stream_receive_window"
			replacements["max_conn_client"] = "max_concurrent_streams"
		} else {
			replacements["recv_window"] = "stream_receive_window"
		}
	}
	changed := false
	for old, name := range replacements {
		if value, ok := opts[old]; ok {
			if _, exists := opts[name]; name != "" && !exists {
				opts[name] = value
			}
			delete(opts, old)
			changed = true
		}
	}
	if !changed {
		return nil
	}
	encoded, err := json.Marshal(opts)
	if err != nil {
		return err
	}
	return tx.Model(row).UpdateColumn(column, json.RawMessage(encoded)).Error
}
