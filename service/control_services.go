package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/deposist/s-ui-x-extended/config"
	"github.com/deposist/s-ui-x-extended/core/capabilities"
	"github.com/deposist/s-ui-x-extended/database/model"
	"gorm.io/gorm"
)

var controlTypes = []string{"manager", "manager-api", "node", "node-manager-api"}

func isControlService(kind string) bool {
	return slices.Contains(controlTypes, kind)
}

type controlOptions struct {
	APIType    string   `json:"api_type"`
	Protocol   string   `json:"protocol_type"`
	APIKey     string   `json:"api_key"`
	Manager    string   `json:"manager"`
	Server     string   `json:"server"`
	ServerPort uint16   `json:"server_port"`
	UUID       string   `json:"uuid"`
	Inbounds   []string `json:"inbounds"`
	Database   struct {
		Driver string `json:"driver"`
		DSN    string `json:"dsn"`
	} `json:"database"`
}

// Resolve the portable default only at runtime so a restored database follows
// S-UI to its new location. Keep custom SQLite URIs and PostgreSQL DSNs intact.
func serviceCoreJSON(row *model.Service) ([]byte, error) {
	raw, err := row.MarshalJSON()
	if err != nil || row.Type != "manager" {
		return raw, err
	}
	var opts map[string]json.RawMessage
	if err := json.Unmarshal(raw, &opts); err != nil {
		return nil, err
	}
	var db struct {
		Driver string `json:"driver"`
		DSN    string `json:"dsn"`
	}
	if opts["database"] == nil {
		return raw, nil
	}
	if err := json.Unmarshal(opts["database"], &db); err != nil {
		return nil, err
	}
	if db.Driver != "sqlite" {
		return raw, nil
	}
	useDefault := db.DSN == "fleet.db"
	if useDefault {
		db.DSN = fleetDatabasePath()
	}
	if panelDatabasePath(db.DSN) {
		return nil, errors.New("the controller requires its own database file")
	}
	if !useDefault {
		return raw, nil
	}
	var database map[string]json.RawMessage
	if err := json.Unmarshal(opts["database"], &database); err != nil {
		return nil, err
	}
	database["dsn"], err = json.Marshal(db.DSN)
	if err != nil {
		return nil, err
	}
	opts["database"], err = json.Marshal(database)
	if err != nil {
		return nil, err
	}
	return json.Marshal(opts)
}

func panelDatabasePath(dsn string) bool {
	file, _, _ := strings.Cut(dsn, "?")
	if strings.HasPrefix(file, "file:") {
		file = strings.TrimPrefix(file, "file:")
		if decoded, err := url.PathUnescape(file); err == nil {
			file = decoded
		}
	}
	path, err := filepath.Abs(file)
	if err != nil {
		return false
	}
	panel, err := filepath.Abs(config.GetDBPath())
	if err != nil {
		return false
	}
	if path == panel {
		return true
	}
	candidate, err := os.Stat(path)
	if err != nil {
		return false
	}
	current, err := os.Stat(panel)
	return err == nil && os.SameFile(candidate, current)
}

var nodeLimiters = capabilities.NodeAdapters.Limiters

// A node and its API retain pointers to the controller and its adapters.
// Rebuild the chain together after validating the candidate transaction.
func controlServiceChange(tx *gorm.DB) (*entityCoreChange, error) {
	var rows []model.Service
	if err := tx.Where("type IN ?", controlTypes).Find(&rows).Error; err != nil {
		return nil, err
	}
	targets := make(map[string]string)
	options := make(map[string]controlOptions)
	hasManager := false
	for _, row := range rows {
		var opt controlOptions
		if err := json.Unmarshal(row.Options, &opt); err != nil {
			return nil, err
		}
		options[row.Tag] = opt
		switch row.Type {
		case "manager":
			if !capabilities.BuildTags()["with_manager"] {
				return nil, errors.New("manager is unavailable in this build")
			}
			if (opt.Database.Driver != "sqlite" && opt.Database.Driver != "postgresql") || strings.TrimSpace(opt.Database.DSN) == "" {
				return nil, errors.New("manager requires a SQLite or PostgreSQL database and a nonempty DSN")
			}
			targets[row.Tag] = "manager"
			hasManager = true
		case "manager-api", "node-manager-api":
			if row.Type == "manager-api" && opt.Protocol != "http" && opt.Protocol != "grpc" {
				return nil, errors.New("manager-api requires http or grpc")
			}
			if strings.TrimSpace(opt.APIKey) == "" || strings.ContainsAny(opt.APIKey, "\r\n") {
				return nil, fmt.Errorf("%s requires a single-line API key", row.Type)
			}
			if opt.APIType == "client" {
				if strings.TrimSpace(opt.Server) == "" || opt.ServerPort == 0 {
					return nil, fmt.Errorf("%s client requires a server and port", row.Type)
				}
				targets[row.Tag] = row.Type
			}
		case "node":
			if strings.TrimSpace(opt.UUID) == "" {
				return nil, errors.New("node requires the identifier registered on the controller")
			}
			if err := validateNodeAdapters(tx, row, opt); err != nil {
				return nil, err
			}
		}
	}
	if !hasManager && capabilities.BuildTags()["with_manager"] && HasNodes(tx) {
		targets[FleetControllerServiceTag] = "manager"
	}
	for _, row := range rows {
		opt := options[row.Tag]
		if row.Type == "manager" || opt.APIType == "client" {
			continue
		}
		client := "node-manager-api"
		if row.Type == "manager-api" {
			client = "manager-api"
		}
		if ref := targets[opt.Manager]; opt.Manager == row.Tag || (ref != "manager" && ref != client) {
			return nil, fmt.Errorf("service %q requires a manager or a %s client, check its manager tag", row.Tag, client)
		}
	}
	return &entityCoreChange{needsRestart: true, restartReason: "controller or node configuration changed"}, nil
}

func validateNodeAdapters(tx *gorm.DB, row model.Service, opt controlOptions) error {
	for _, tag := range opt.Inbounds {
		var count int64
		if err := tx.Model(&model.Inbound{}).Where("tag = ? AND type IN ?", tag, capabilities.NodeAdapters.Inbounds).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return fmt.Errorf("node %q cannot manage inbound %q, check its tag and protocol", row.Tag, tag)
		}
	}
	raw := optionsMapOf(row.Options)
	for field, kind := range nodeLimiters {
		tags, _ := raw[field].([]any)
		for _, tag := range tags {
			var count int64
			if err := tx.Model(&model.Outbound{}).Where("type = ? AND tag = ?", kind, tag).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				return fmt.Errorf("node %q requires a %s with tag %q", row.Tag, kind, tag)
			}
		}
	}
	return nil
}
