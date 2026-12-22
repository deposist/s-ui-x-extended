package service

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"slices"
	"sync"
)

func validateSnell(data []byte) error {
	var options struct {
		Version  int    `json:"version"`
		PSK      string `json:"psk"`
		UserKey  string `json:"userkey"`
		Mode     string `json:"mode"`
		ObfsMode string `json:"obfs_mode"`
	}
	if err := json.Unmarshal(data, &options); err != nil {
		return err
	}
	if options.PSK == "" || options.Version == 6 && (len(options.PSK) < 12 || len(options.PSK) > 255) {
		return errors.New("Snell requires a PSK (12 to 255 bytes for version 6)")
	}
	if len(options.UserKey) > 255 {
		return errors.New("Snell user key exceeds 255 bytes")
	}
	if !slices.Contains([]string{"", "none", "http", "tls"}, options.ObfsMode) ||
		!slices.Contains([]string{"", "default", "unshaped", "unsafe-raw"}, options.Mode) {
		return errors.New("unsupported Snell mode")
	}
	return nil
}

var inactiveSnellKey = sync.OnceValue(rand.Text)

// An empty user list makes the core accept the shared PSK alone. Keep the
// managed listener closed to former clients when the last account is disabled.
// The temporary key never enters a subscription or the database.
func applySnellUsers(inbound map[string]any, users []json.RawMessage) error {
	shared, _ := inbound["snell_psk_only"].(bool)
	delete(inbound, "snell_psk_only")
	if shared {
		if len(users) > 0 {
			return errors.New("Snell shared-key mode cannot be combined with assigned clients")
		}
		delete(inbound, "users")
		return nil
	}
	if len(users) == 0 {
		inbound["psk"] = inactiveSnellKey()
		return nil
	}
	seen := make(map[string]bool, len(users))
	for _, user := range users {
		var entry struct {
			Key string `json:"userkey"`
		}
		if err := json.Unmarshal(user, &entry); err != nil {
			return err
		}
		if entry.Key == "" || len(entry.Key) > 255 || seen[entry.Key] {
			return errors.New("Snell needs a unique user key of 1 to 255 bytes for each client")
		}
		seen[entry.Key] = true
	}
	return nil
}
