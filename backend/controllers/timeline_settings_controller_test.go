package controllers

import (
	"bytes"
	"encoding/json"
	"meerkat/middleware"
	"meerkat/models"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTimelineSettingsEndpoints(t *testing.T) {
	db, router := setupRouter()
	require.NoError(t, db.AutoMigrate(&models.AppSetting{}))

	var user models.User
	db.First(&user)
	user.IsAdmin = true
	db.Save(&user)

	router.Use(middleware.AdminMiddleware())
	router.GET("/admin/timeline-settings", GetTimelineSettings)
	router.PUT("/admin/timeline-settings", middleware.ValidateJSONMiddleware(&models.TimelineSettings{}), UpdateTimelineSettings)

	getRec := httptest.NewRecorder()
	router.ServeHTTP(getRec, httptest.NewRequest("GET", "/admin/timeline-settings", nil))
	assert.Equal(t, http.StatusOK, getRec.Code)
	var cfg models.TimelineSettings
	require.NoError(t, json.Unmarshal(getRec.Body.Bytes(), &cfg))
	assert.Equal(t, 2, cfg.Months)

	putRec := httptest.NewRecorder()
	putReq, _ := http.NewRequest("PUT", "/admin/timeline-settings", bytes.NewBufferString(`{"months":6}`))
	putReq.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(putRec, putReq)
	assert.Equal(t, http.StatusOK, putRec.Code)

	var saved models.AppSetting
	require.NoError(t, db.Where("key = ?", "timeline_default_months").First(&saved).Error)
	assert.Equal(t, "6", saved.Value)
}

func TestTimelineSettingsEndpointsRequireAdmin(t *testing.T) {
	db, router := setupRouter()
	require.NoError(t, db.AutoMigrate(&models.AppSetting{}))
	router.Use(middleware.AdminMiddleware())
	router.GET("/admin/timeline-settings", GetTimelineSettings)

	var user models.User
	db.First(&user)
	assert.False(t, user.IsAdmin)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("GET", "/admin/timeline-settings", nil))
	assert.Equal(t, http.StatusForbidden, rec.Code)
}

func TestTimelineSettingsEndpointRejectsInvalidMonths(t *testing.T) {
	db, router := setupRouter()
	require.NoError(t, db.AutoMigrate(&models.AppSetting{}))

	var user models.User
	db.First(&user)
	user.IsAdmin = true
	db.Save(&user)

	router.Use(middleware.AdminMiddleware())
	router.PUT("/admin/timeline-settings", middleware.ValidateJSONMiddleware(&models.TimelineSettings{}), UpdateTimelineSettings)

	req, _ := http.NewRequest("PUT", "/admin/timeline-settings", bytes.NewBufferString(`{"months":61}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusBadRequest, rec.Code)

	var saved int64
	err := db.Model(&models.AppSetting{}).Where("key = ?", "timeline_default_months").Count(&saved).Error
	require.NoError(t, err)
	assert.Zero(t, saved)
}
