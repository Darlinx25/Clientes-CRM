package services

import (
	"errors"
	"fmt"
	"meerkat/models"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

const timelineDefaultMonthsKey = "timeline_default_months"

// DefaultTimelineMonths is the product default when the admin has not set a
// value or the stored value is invalid. It is a technical fallback only; the
// active value is always read from app_settings.
const DefaultTimelineMonths = 2

// GetTimelineSettings reads the admin-configured default date range for the
// global timeline. A missing or corrupt value falls back to the product default.
func GetTimelineSettings(db *gorm.DB) (models.TimelineSettings, error) {
	cfg := models.TimelineSettings{Months: DefaultTimelineMonths}

	var row models.AppSetting
	if err := db.Where("key = ?", timelineDefaultMonthsKey).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return cfg, nil
		}
		return cfg, err
	}

	months, err := strconv.Atoi(strings.TrimSpace(row.Value))
	if err != nil || months < 0 || months > 60 {
		return cfg, nil
	}
	cfg.Months = months
	return cfg, nil
}

// SaveTimelineSettings validates and persists the default range in one row.
func SaveTimelineSettings(db *gorm.DB, in models.TimelineSettings) error {
	if in.Months < 0 || in.Months > 60 {
		return &ConfigValidationError{
			Field: "months",
			Err:   fmt.Errorf("los meses deben estar entre 0 y 60 (0 = sin filtro)"),
		}
	}
	return setSetting(db, timelineDefaultMonthsKey, strconv.Itoa(in.Months))
}
