package database

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/deposist/s-ui-x-extended/database/model"
	"github.com/deposist/s-ui-x-extended/util/common"
)

func TestAdaptArchivesRemovedServices(t *testing.T) {
	dir := makeDBTempDir(t, "s-ui-adapt-services-")
	t.Setenv("SUI_DB_FOLDER", dir)
	if err := InitDB(filepath.Join(dir, "s-ui.db")); err != nil {
		if strings.Contains(err.Error(), "go-sqlite3 requires cgo") {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	t.Cleanup(func() { closeMainDB(t) })
	d := GetDB()
	if err := d.Create(&[]model.Tls{{Id: 3, Name: "first"}, {Id: 5, Name: "second"}}).Error; err != nil {
		t.Fatal(err)
	}
	rows := []model.Service{
		{Type: "ccm", Tag: "old-a", TlsId: 3, Options: json.RawMessage(`{"users":[{"name":"one"}]}`)},
		{Type: "ocm", Tag: "old-b", TlsId: 5, Options: json.RawMessage(`{"listen":"127.0.0.1"}`)},
		{Type: "derp", Tag: "active", Options: json.RawMessage(`{"listen_port":8443}`)},
	}
	if err := d.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if err := d.Exec(`CREATE TRIGGER deny_delete BEFORE DELETE ON services BEGIN SELECT RAISE(ABORT, 'busy'); END`).Error; err != nil {
		t.Fatal(err)
	}
	if err := archiveRemovedServices(d); err == nil {
		t.Fatal("expected deletion to fail")
	}
	var count int64
	if err := d.Model(&model.Service{}).Count(&count).Error; err != nil || count != 3 || d.Migrator().HasTable("retired_services") {
		t.Fatalf("failed migration was not rolled back, rows=%d, err=%v", count, err)
	}
	if err := d.Exec("DROP TRIGGER deny_delete").Error; err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := AdaptToCurrentVersion(); err != nil {
			t.Fatal(err)
		}
	}
	var active, archived []model.Service
	if err := d.Find(&active).Error; err != nil || len(active) != 1 || active[0].Tag != "active" {
		t.Fatalf("active services changed unexpectedly, count=%d, err=%v", len(active), err)
	}
	if err := d.Table("retired_services").Order("id").Find(&archived).Error; err != nil || len(archived) != 2 {
		t.Fatalf("expected both removed services exactly once, count=%d, err=%v", len(archived), err)
	}
	for i, row := range archived {
		want := rows[i]
		if row.Id != want.Id || row.Type != want.Type || row.Tag != want.Tag || row.TlsId != want.TlsId || !bytes.Equal(row.Options, want.Options) {
			t.Fatalf("service %d was not preserved", want.Id)
		}
	}
	if err := d.Create(&model.Service{Type: "derp", Tag: rows[0].Tag}).Error; err != nil {
		t.Fatalf("retired tag is still reserved: %v", err)
	}
}

// TestAdaptRehashesLegacyPlaintextPassword simulates an imported legacy backup
// where the admin password is still plaintext, runs the post-migration
// adaptation, and asserts that the stored password is now a bcrypt hash that
// still validates the original plaintext.
func TestAdaptRehashesLegacyPlaintextPassword(t *testing.T) {
	dbDir := makeDBTempDir(t, "s-ui-adapt-test-")
	t.Setenv("SUI_DB_FOLDER", dbDir)
	if err := InitDB(filepath.Join(dbDir, "s-ui.db")); err != nil {
		if strings.Contains(err.Error(), "go-sqlite3 requires cgo") {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	t.Cleanup(func() { closeMainDB(t) })

	// Replace the auto-generated admin password with a plaintext value, as
	// it would appear in a backup made against an older S-UI version.
	d := GetDB()
	if err := d.Model(&model.User{}).Where("username = ?", "admin").Update("password", "legacy-plaintext").Error; err != nil {
		t.Fatal(err)
	}

	if err := AdaptToCurrentVersion(); err != nil {
		t.Fatal(err)
	}

	var stored string
	if err := d.Model(&model.User{}).Select("password").Where("username = ?", "admin").Scan(&stored).Error; err != nil {
		t.Fatal(err)
	}
	if !common.IsPasswordHash(stored) {
		t.Fatalf("password was not migrated, still plaintext: %q", stored)
	}
	ok, _ := common.CheckPassword(stored, "legacy-plaintext")
	if !ok {
		t.Fatal("rehashed password no longer validates the original plaintext")
	}
	// A second adapt run must be a no-op and must not double-hash.
	if err := AdaptToCurrentVersion(); err != nil {
		t.Fatal(err)
	}
	var second string
	if err := d.Model(&model.User{}).Select("password").Where("username = ?", "admin").Scan(&second).Error; err != nil {
		t.Fatal(err)
	}
	if second != stored {
		t.Fatal("AdaptToCurrentVersion is not idempotent; password changed on second run")
	}
}

// TestAdaptBumpsVersionSetting asserts the settings.version row is upgraded
// to the current build version regardless of whether it was missing or stale.
func TestAdaptBumpsVersionSetting(t *testing.T) {
	dbDir := makeDBTempDir(t, "s-ui-adapt-test-")
	t.Setenv("SUI_DB_FOLDER", dbDir)
	if err := InitDB(filepath.Join(dbDir, "s-ui.db")); err != nil {
		if strings.Contains(err.Error(), "go-sqlite3 requires cgo") {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	t.Cleanup(func() { closeMainDB(t) })

	d := GetDB()
	// Pretend the imported backup carries a stale version pin.
	if err := d.Model(&model.Setting{}).Where("key = ?", "version").Update("value", "1.0.0").Error; err != nil {
		t.Fatal(err)
	}
	if err := AdaptToCurrentVersion(); err != nil {
		t.Fatal(err)
	}
	var version string
	if err := d.Model(&model.Setting{}).Select("value").Where("key = ?", "version").Scan(&version).Error; err != nil {
		t.Fatal(err)
	}
	if version == "1.0.0" || version == "" {
		t.Fatalf("version was not bumped: %q", version)
	}
}

func TestAdaptDoesNotDowngradeFutureVersionSetting(t *testing.T) {
	dbDir := makeDBTempDir(t, "s-ui-adapt-test-")
	t.Setenv("SUI_DB_FOLDER", dbDir)
	if err := InitDB(filepath.Join(dbDir, "s-ui.db")); err != nil {
		if strings.Contains(err.Error(), "go-sqlite3 requires cgo") {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	t.Cleanup(func() { closeMainDB(t) })

	d := GetDB()
	const futureVersion = "99.0.0"
	if err := d.Model(&model.Setting{}).Where("key = ?", "version").Update("value", futureVersion).Error; err != nil {
		t.Fatal(err)
	}
	if err := AdaptToCurrentVersion(); err != nil {
		t.Fatal(err)
	}
	var version string
	if err := d.Model(&model.Setting{}).Select("value").Where("key = ?", "version").Scan(&version).Error; err != nil {
		t.Fatal(err)
	}
	if version != futureVersion {
		t.Fatalf("future version was downgraded: got %q want %q", version, futureVersion)
	}
}

func TestCompareVersionUsesSharedSemverPolicy(t *testing.T) {
	cases := []struct {
		left  string
		right string
		want  int
	}{
		{left: "v1.5.2-beta-hotfix2", right: "1.5.2", want: -1},
		{left: "1.6.0", right: "1.5.9", want: 1},
		{left: "1.4.9", right: "1.5.0", want: -1},
	}
	for _, tc := range cases {
		got, ok := compareVersion(tc.left, tc.right)
		if !ok || got != tc.want {
			t.Fatalf("compareVersion(%q, %q) = %d, %v; want %d, true", tc.left, tc.right, got, ok, tc.want)
		}
	}
}
