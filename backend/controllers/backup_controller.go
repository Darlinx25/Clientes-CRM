package controllers

import (
	"errors"
	"net/http"

	apperrors "meerkat/errors"
	"meerkat/middleware"
	"meerkat/models"
	"meerkat/services"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// CreateBackup generates a snapshot archive of the database and profile photos
// in the server's backup folder. Safe to call while the app is serving: the
// snapshot is taken via VACUUM INTO on a separate connection.
//
//	POST /api/v1/admin/backup (admin only)
func CreateBackup(c *gin.Context) {
	cfg := currentConfig(c)

	result, err := services.CreateBackup(cfg.DBPath, cfg.ProfilePhotoDir, cfg.BackupDir)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create backup: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetAutoBackupSchedule returns the configured automatic backup schedule.
//
//	GET /api/v1/admin/auto-backup (admin only)
func GetAutoBackupSchedule(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	schedule, err := services.GetAutoBackupConfig(db)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to load automatic backup settings").WithError(err))
		return
	}

	c.JSON(http.StatusOK, schedule)
}

// UpdateAutoBackupSchedule validates and persists the automatic backup
// schedule. The running poller applies it on its next tick, so no restart is
// needed for the change to take effect.
//
//	PUT /api/v1/admin/auto-backup (admin only)
func UpdateAutoBackupSchedule(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)

	input, gvErr := middleware.GetValidated[models.AutoBackupInput](c)
	if gvErr != nil {
		apperrors.AbortWithError(c, gvErr)
		return
	}

	schedule := services.AutoBackupConfig{
		Enabled:  input.Enabled,
		Weekday:  input.Weekday,
		Time:     input.Time,
		Timezone: input.Timezone,
	}
	if err := services.SaveAutoBackupConfig(db, schedule); err != nil {
		var verr *services.ConfigValidationError
		if errors.As(err, &verr) {
			apperrors.AbortWithError(c, apperrors.ErrInvalidInput(verr.Field, verr.Err.Error()))
			return
		}
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to save automatic backup settings").WithError(err))
		return
	}

	saved, err := services.GetAutoBackupConfig(db)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to reload automatic backup settings").WithError(err))
		return
	}
	c.JSON(http.StatusOK, saved)
}

// GetNoteBillingConfig returns the admin-editable labels/colors shown on notes.
// Any authenticated user may read them so labels render for everyone.
//
//	GET /api/v1/note-billing-config (authenticated)
func GetNoteBillingConfig(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	config, err := services.GetNoteBillingConfig(db)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to load note billing settings").WithError(err))
		return
	}
	c.JSON(http.StatusOK, config)
}

// UpdateNoteBillingConfig validates and persists the labels/colors for the
// three fixed note billing statuses.
//
//	PUT /api/v1/admin/note-billing-config (admin only)
func UpdateNoteBillingConfig(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	input, gvErr := middleware.GetValidated[services.NoteBillingConfig](c)
	if gvErr != nil {
		apperrors.AbortWithError(c, gvErr)
		return
	}
	if err := services.SaveNoteBillingConfig(db, *input); err != nil {
		var verr *services.ConfigValidationError
		if errors.As(err, &verr) {
			apperrors.AbortWithError(c, apperrors.ErrInvalidInput(verr.Field, verr.Err.Error()))
			return
		}
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to save note billing settings").WithError(err))
		return
	}
	saved, err := services.GetNoteBillingConfig(db)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to reload note billing settings").WithError(err))
		return
	}
	c.JSON(http.StatusOK, saved)
}

// GetTimelineSettings returns the global default date range. It is readable by
// every authenticated user; only admins can change it.
//
//	GET /api/v1/timeline-settings (authenticated)
//	GET /api/v1/admin/timeline-settings (admin only, kept for compatibility)
func GetTimelineSettings(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	settings, err := services.GetTimelineSettings(db)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to load timeline settings").WithError(err))
		return
	}
	c.JSON(http.StatusOK, settings)
}

// UpdateTimelineSettings validates and persists the global timeline default.
//
//	PUT /api/v1/admin/timeline-settings (admin only)
func UpdateTimelineSettings(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	input, gvErr := middleware.GetValidated[models.TimelineSettings](c)
	if gvErr != nil {
		apperrors.AbortWithError(c, gvErr)
		return
	}
	if err := services.SaveTimelineSettings(db, *input); err != nil {
		var verr *services.ConfigValidationError
		if errors.As(err, &verr) {
			apperrors.AbortWithError(c, apperrors.ErrInvalidInput(verr.Field, verr.Err.Error()))
			return
		}
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to save timeline settings").WithError(err))
		return
	}
	saved, err := services.GetTimelineSettings(db)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to reload timeline settings").WithError(err))
		return
	}
	c.JSON(http.StatusOK, saved)
}
