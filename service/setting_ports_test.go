package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/deposist/s-ui-x-extended/database"
	"gorm.io/gorm"
)

func TestConfigSaveRejectsInvalidListenerPortsWithoutPersisting(t *testing.T) {
	for _, key := range []string{"webPort", "subPort"} {
		for _, value := range []string{"junk", "0", "-1", "65536"} {
			t.Run(key+"/"+value, func(t *testing.T) {
				initSettingTestDB(t)
				settings := &SettingService{}
				before, err := settings.getString(key)
				if err != nil {
					t.Fatal(err)
				}
				payload, _ := json.Marshal(map[string]string{key: value})
				config := NewConfigServiceWithRuntime(NewRuntimeWithCoreProvider(nil))
				if _, err := config.Save("settings", "set", payload, "", "admin", "example.com"); err == nil {
					t.Fatal("invalid listener port was accepted")
				}
				after, err := settings.getString(key)
				if err != nil || after != before {
					t.Fatalf("invalid port changed persisted settings: before=%q after=%q err=%v", before, after, err)
				}
			})
		}
	}
}

func TestConfigSaveAcceptsListenerPortBoundaries(t *testing.T) {
	for _, key := range []string{"webPort", "subPort"} {
		initSettingTestDB(t)
		config := NewConfigServiceWithRuntime(NewRuntimeWithCoreProvider(nil))
		for _, value := range []string{"1", "65535"} {
			payload, _ := json.Marshal(map[string]string{key: value})
			if _, err := config.Save("settings", "set", payload, "", "admin", "example.com"); err != nil {
				t.Fatalf("%s=%s: %v", key, value, err)
			}
		}
	}
}

func TestPartialSettingsUseTheCurrentTransaction(t *testing.T) {
	s := initSettingTestDB(t)
	err := database.GetDB().Transaction(func(tx *gorm.DB) error {
		save := func(patch map[string]string) error {
			body, err := json.Marshal(patch)
			if err != nil {
				t.Fatal(err)
			}
			return s.Save(tx, body)
		}
		for _, patch := range []map[string]string{
			{"webPort": "9443", "webListen": "127.0.0.1", "subListen": "127.0.0.2"},
			{"subPort": "9443"},
			{"subJsonPath": "json-new"},
			{"ipCertTargetIP": "93.184.216.34"},
			{"ipCertEnabled": "true"},
			{"timeLocation": "UTC"},
		} {
			if err := save(patch); err != nil {
				t.Fatalf("rejected %v: %v", patch, err)
			}
		}
		for _, patch := range []map[string]string{
			{"webListen": ""},
			{"subListen": "::ffff:127.0.0.1"},
			{"subListen": "127.0.0.1:8443"},
			{"webListen": " http://localhost"},
			{"subClashPath": "/json-new/"},
			{"ipCertTargetIP": ""},
			{"timeLocation": "invalid/time/zone"},
		} {
			if err := save(patch); err == nil {
				t.Fatalf("accepted incompatible settings %v", patch)
			}
		}
		return save(map[string]string{"ipCertEnabled": "false", "ipCertTargetIP": ""})
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.ValidateStartupSettings(); err != nil {
		t.Fatalf("saved settings cannot start: %v", err)
	}
}

func TestSettingsRejectUnmatchedCertificateAndKey(t *testing.T) {
	s := initSettingTestDB(t)
	dir := t.TempDir()
	cert, key := makeSelfSignedCertPEM(t, time.Now().Add(time.Hour))
	_, mismatch := makeSelfSignedCertPEM(t, time.Now().Add(time.Hour))
	write := func(name string, data []byte) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	certPath := write("server.crt", cert)
	keyPath := write("server.key", key)
	wrongKey := write("mismatch.key", mismatch)
	save := func(patch map[string]string) error {
		body, err := json.Marshal(patch)
		if err != nil {
			t.Fatal(err)
		}
		return s.Save(database.GetDB(), body)
	}
	for _, prefix := range []string{"web", "sub"} {
		certField, keyField := prefix+"CertFile", prefix+"KeyFile"
		if err := save(map[string]string{certField: certPath}); err == nil {
			t.Fatal("accepted certificate without key")
		}
		if err := save(map[string]string{certField: certPath, keyField: keyPath}); err != nil {
			t.Fatal(err)
		}
		for _, invalid := range []string{wrongKey, "", dir} {
			if err := save(map[string]string{keyField: invalid}); err == nil {
				t.Fatal("accepted mismatched or missing key")
			}
		}
		if got, err := s.getString(keyField); err != nil || got != keyPath {
			t.Fatalf("%s did not retain the previous key", keyField)
		}
		if err := save(map[string]string{certField: "", keyField: ""}); err != nil {
			t.Fatal(err)
		}
	}
}
