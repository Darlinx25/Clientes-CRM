package services

import (
	"meerkat/models"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func timelineSettings(months int) models.TimelineSettings {
	return models.TimelineSettings{Months: months}
}

func timelineSettingsTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&modelSettingAlias{}))
	return db
}

func TestTimelineSettingsDefaultsAndPersistence(t *testing.T) {
	db := timelineSettingsTestDB(t)

	cfg, err := GetTimelineSettings(db)
	require.NoError(t, err)
	assert.Equal(t, DefaultTimelineMonths, cfg.Months)

	for _, months := range []int{0, 2, 60} {
		require.NoError(t, SaveTimelineSettings(db, timelineSettings(months)))
		saved, err := GetTimelineSettings(db)
		require.NoError(t, err)
		assert.Equal(t, months, saved.Months)
	}
}

func TestTimelineSettingsRejectsInvalidValuesAndKeepsPrevious(t *testing.T) {
	db := timelineSettingsTestDB(t)
	require.NoError(t, SaveTimelineSettings(db, timelineSettings(6)))

	for _, months := range []int{-1, 61} {
		err := SaveTimelineSettings(db, timelineSettings(months))
		require.Error(t, err)
		var verr *ConfigValidationError
		require.ErrorAs(t, err, &verr)
		assert.Equal(t, "months", verr.Field)
	}

	saved, err := GetTimelineSettings(db)
	require.NoError(t, err)
	assert.Equal(t, 6, saved.Months)
}

func TestTimelineSettingsFallsBackOnCorruptValue(t *testing.T) {
	db := timelineSettingsTestDB(t)
	require.NoError(t, setSetting(db, timelineDefaultMonthsKey, "not-a-number"))

	saved, err := GetTimelineSettings(db)
	require.NoError(t, err)
	assert.Equal(t, DefaultTimelineMonths, saved.Months)
}
