package services

import (
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func noteBillingTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&modelSettingAlias{}))
	return db
}

// modelSettingAlias keeps this unit test isolated from the migration path.
type modelSettingAlias struct {
	Key   string `gorm:"primaryKey;column:key"`
	Value string `gorm:"not null;default ''"`
}

func (modelSettingAlias) TableName() string { return "app_settings" }

func TestNoteBillingConfigDefaultsAndPersistence(t *testing.T) {
	db := noteBillingTestDB(t)

	cfg, err := GetNoteBillingConfig(db)
	require.NoError(t, err)
	assert.Equal(t, DefaultNoteBillingConfig(), cfg)
	assert.Equal(t, "#f2c94c", cfg.Pending.Color)
	assert.Equal(t, "#9e9e9e", cfg.NotInvoiced.Color)
	assert.Equal(t, "#27ae60", cfg.Invoiced.Color)

	cfg.Pending.Label = "Facturar al cierre"
	cfg.Invoiced.Color = "#123456"
	require.NoError(t, SaveNoteBillingConfig(db, cfg))

	saved, err := GetNoteBillingConfig(db)
	require.NoError(t, err)
	assert.Equal(t, cfg, saved)
}

func TestNoteBillingConfigRejectsInvalidValuesWithoutOverwriting(t *testing.T) {
	db := noteBillingTestDB(t)
	original := DefaultNoteBillingConfig()
	require.NoError(t, SaveNoteBillingConfig(db, original))

	bad := original
	bad.Invoiced.Label = ""
	assert.Error(t, SaveNoteBillingConfig(db, bad))

	bad = original
	bad.Pending.Color = "red"
	assert.Error(t, SaveNoteBillingConfig(db, bad))

	saved, err := GetNoteBillingConfig(db)
	require.NoError(t, err)
	assert.Equal(t, original, saved)
}

func TestIsValidNoteBillingStatus(t *testing.T) {
	for _, status := range []string{NoteBillingPending, NoteBillingNotInvoiced, NoteBillingInvoiced} {
		assert.True(t, IsValidNoteBillingStatus(status))
	}
	assert.False(t, IsValidNoteBillingStatus("unknown"))
}
