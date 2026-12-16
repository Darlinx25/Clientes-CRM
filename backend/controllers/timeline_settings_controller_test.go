package controllers

import (
	"bytes"
	"encoding/json"
	"meerkat/middleware"
	"meerkat/models"
	"meerkat/services"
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

func TestTimelineSettingsPublicReadIsGlobal(t *testing.T) {
	db, router := setupRouter()
	require.NoError(t, db.AutoMigrate(&models.AppSetting{}))
	require.NoError(t, services.SaveTimelineSettings(db, models.TimelineSettings{Months: 5}))

	router.GET("/timeline-settings", GetTimelineSettings)
	adminGroup := router.Group("/admin")
	adminGroup.Use(middleware.AdminMiddleware())
	adminGroup.GET("/timeline-settings", GetTimelineSettings)
	adminGroup.PUT("/timeline-settings", middleware.ValidateJSONMiddleware(&models.TimelineSettings{}), UpdateTimelineSettings)

	// Regular users get the same value the admin configured.
	var user models.User
	db.First(&user)
	assert.False(t, user.IsAdmin)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest("GET", "/timeline-settings", nil))
	require.Equal(t, http.StatusOK, rec.Code)
	var cfg models.TimelineSettings
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &cfg))
	assert.Equal(t, 5, cfg.Months)

	// Writing remains admin-only.
	putReq, _ := http.NewRequest("PUT", "/admin/timeline-settings", bytes.NewBufferString(`{"months":9}`))
	putReq.Header.Set("Content-Type", "application/json")
	putRec := httptest.NewRecorder()
	router.ServeHTTP(putRec, putReq)
	assert.Equal(t, http.StatusForbidden, putRec.Code)

	var saved models.AppSetting
	require.NoError(t, db.Where("key = ?", "timeline_default_months").First(&saved).Error)
	assert.Equal(t, "5", saved.Value)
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
