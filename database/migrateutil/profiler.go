package migrateutil

import (
	"encoding/json"
	"net/netip"
	"strconv"

	"github.com/deposist/s-ui-x-extended/database/model"

	"gorm.io/gorm"
)

// MigrateProfilerListeners converts the former host:port input to the
// separate address and port that sing-box accepts. Preserve an explicit
// port and never widen the listener when an address cannot be parsed.
func MigrateProfilerListeners(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var rows []model.Service
		if err := tx.Where("type = ?", "profiler").Find(&rows).Error; err != nil {
			return err
		}
		for _, row := range rows {
			var options map[string]json.RawMessage
			if len(row.Options) == 0 {
				continue
			}
			if err := json.Unmarshal(row.Options, &options); err != nil {
				return err
			}
			changed := false
			for _, key := range []string{"read_timeout", "write_timeout", "proxy_protocol", "proxy_protocol_accept_no_header"} {
				if _, ok := options[key]; ok {
					delete(options, key)
					changed = true
				}
			}
			var listen string
			if json.Unmarshal(options["listen"], &listen) == nil {
				if addr, err := netip.ParseAddrPort(listen); err == nil {
					options["listen"] = json.RawMessage(strconv.Quote(addr.Addr().String()))
					if _, ok := options["listen_port"]; !ok {
						options["listen_port"] = json.RawMessage(strconv.Itoa(int(addr.Port())))
					}
					changed = true
				}
			}
			if !changed {
				continue
			}
			data, err := json.Marshal(options)
			if err != nil {
				return err
			}
			if err := tx.Model(&row).Update("options", json.RawMessage(data)).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
