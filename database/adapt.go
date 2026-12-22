package database

import (
	"github.com/deposist/s-ui-x-extended/config"
	"github.com/deposist/s-ui-x-extended/database/migrateutil"
	"github.com/deposist/s-ui-x-extended/database/model"
	"github.com/deposist/s-ui-x-extended/logger"
	"github.com/deposist/s-ui-x-extended/util/common"

	"gorm.io/gorm"
)

// AdaptToCurrentVersion performs idempotent post-migration adjustments that
// ensure a database imported from an older S-UI version is fully usable on the
// current build:
//
//  1. Plaintext admin/user passwords are rehashed with bcrypt.
//  2. Any remaining default user state is normalized (random password if a
//     legacy backup contained the historical "admin" plaintext default).
//  3. Indexes added by this fork are (re-)created if missing.
//  4. The `settings.version` row is updated to the current version so that
//     `cmd/migration` skips running again on the next startup.
//
// All steps are idempotent: running the function multiple times is safe.
//
// AdaptToCurrentVersion expects the package-level `db` to be open. It must be
// called after `InitDB` (so AutoMigrate already ran), but before the panel
// starts serving traffic.
func AdaptToCurrentVersion() error {
	if db == nil {
		return common.NewError("AdaptToCurrentVersion: database not initialized")
	}
	if err := ensureIndexes(); err != nil {
		return err
	}
	if err := rehashLegacyPasswords(db); err != nil {
		return err
	}
	if err := migrateutil.MigrateLegacyInboundRuleActionFields(db); err != nil {
		return err
	}
	if err := migrateutil.MigrateCoreOptions(db); err != nil {
		return err
	}
	if err := migrateutil.MigrateProfilerListeners(db); err != nil {
		return err
	}
	if err := archiveRemovedServices(db); err != nil {
		return err
	}
	if err := bumpVersionSetting(db); err != nil {
		return err
	}
	return nil
}

// Archived options can contain credentials. Keep them inside the original
// database, outside the active services, API responses and generated configs.
func archiveRemovedServices(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		removedTypes := []string{"ccm", "ocm", "admin-panel"}
		retired := tx.Model(&model.Service{}).Where("type IN ?", removedTypes)
		var count int64
		if err := retired.Count(&count).Error; err != nil || count == 0 {
			return err
		}
		if err := tx.Exec(`CREATE TABLE IF NOT EXISTS retired_services (
			id INTEGER, type TEXT, tag TEXT, tls_id INTEGER, options BLOB
		)`).Error; err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO retired_services (id, type, tag, tls_id, options)
			SELECT id, type, tag, tls_id, options FROM services WHERE type IN ?`, removedTypes).Error; err != nil {
			return err
		}
		return retired.Delete(&model.Service{}).Error
	})
}

// rehashLegacyPasswords scans the users table and rewrites any password field
// that is not already a bcrypt hash. The wire format from `common.HashPassword`
// stores the bcrypt blob behind a `bcrypt:` prefix; raw `$2[aby]$...` blobs
// (which old backups never had, but might appear via manual edits) are also
// considered hashed.
func rehashLegacyPasswords(tx *gorm.DB) error {
	var users []model.User
	if err := tx.Model(model.User{}).Find(&users).Error; err != nil {
		return err
	}
	for _, user := range users {
		if user.Password == "" {
			continue
		}
		if common.IsPasswordHash(user.Password) {
			continue
		}
		hashed, err := common.HashPassword(user.Password)
		if err != nil {
			return err
		}
		if err := tx.Model(model.User{}).Where("id = ?", user.Id).Update("password", hashed).Error; err != nil {
			return err
		}
		logger.Infof("backup adapt: rehashed plaintext password for user %q", user.Username)
	}
	return nil
}

// bumpVersionSetting writes the current build version into the `settings`
// table so the migration runner does not re-run already-applied migrations on
// the next start.
func bumpVersionSetting(tx *gorm.DB) error {
	current := config.GetVersion()
	if current == "" {
		return nil
	}
	var existing model.Setting
	err := tx.Model(model.Setting{}).Where("key = ?", "version").First(&existing).Error
	if IsNotFound(err) {
		return tx.Create(&model.Setting{Key: "version", Value: current}).Error
	}
	if err != nil {
		return err
	}
	// s-ui-x-extended uses its own versioning line (1.0.0-betaN) which is
	// semver-lower than upstream releases (1.5.x). Always update when the
	// major version matches (so upstream 1.4.x/1.5.x schemas are stamped to
	// the current build version). Only skip when the DB version is from a
	// different major AND semver-higher (a genuine future release).
	if existing.Value == current {
		return nil
	}
	dbSem, okDB := config.ParseSemver(existing.Value)
	curSem, okCur := config.ParseSemver(current)
	if okDB && okCur && dbSem.Major != curSem.Major {
		cmp, ok := config.CompareVersions(existing.Value, current)
		if ok && cmp > 0 {
			return nil // don't downgrade a future-version DB
		}
	}
	return tx.Model(model.Setting{}).Where("key = ?", "version").Update("value", current).Error
}

func compareVersion(left string, right string) (int, bool) {
	return config.CompareVersions(left, right)
}
