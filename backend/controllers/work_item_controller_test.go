package controllers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"meerkat/middleware"
	"meerkat/models"
	"meerkat/services"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func TestWorkItemCRUDAndExport(t *testing.T) {
	db, router := setupRouter()
	var user models.User
	db.First(&user)

	contact := models.Contact{UserID: user.ID, Firstname: "Ana", Lastname: "Perez"}
	require.NoError(t, db.Create(&contact).Error)

	router.POST("/works", middleware.ValidateJSONMiddleware(&models.WorkInput{}), CreateWorkItem)
	router.GET("/works", GetAllWorkItems)
	router.GET("/works/export", ExportWorkItemsXLSX)
	router.GET("/contacts/:id/works", GetWorksForContact)
	router.PATCH("/works/:id/billing-status", middleware.ValidateJSONMiddleware(&models.NoteBillingStatusInput{}), UpdateWorkItemBillingStatus)
	router.DELETE("/works/:id", DeleteWorkItem)

	body, _ := json.Marshal(models.WorkInput{Title: "Balance", Content: "Balance anual", Date: time.Now().Format(time.RFC3339), ContactID: contact.ID})
	req, _ := http.NewRequest("POST", "/works", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)
	var created struct {
		Work models.WorkItem `json:"work"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))
	assert.Equal(t, "pending", created.Work.BillingStatus)
	assert.Equal(t, contact.ID, created.Work.ContactID)

	req, _ = http.NewRequest("GET", "/works?search=balance", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var list struct {
		Works []models.WorkItem `json:"works"`
		Total int64             `json:"total"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
	assert.EqualValues(t, 1, list.Total)
	require.Len(t, list.Works, 1)
	assert.Equal(t, "Ana Perez", (list.Works[0].Contact.Firstname + " " + list.Works[0].Contact.Lastname))

	req, _ = http.NewRequest("GET", "/contacts/"+strconv.Itoa(int(contact.ID))+"/works", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	// billing permission denied for regular user without permission
	statusBody, _ := json.Marshal(models.NoteBillingStatusInput{Status: services.NoteBillingInvoiced})
	req, _ = http.NewRequest("PATCH", "/works/"+strconv.Itoa(int(created.Work.ID))+"/billing-status", bytes.NewBuffer(statusBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusForbidden, w.Code)

	// grant permission
	require.NoError(t, db.Model(&models.User{}).Where("id = ?", user.ID).Update("can_manage_note_billing", true).Error)
	req, _ = http.NewRequest("PATCH", "/works/"+strconv.Itoa(int(created.Work.ID))+"/billing-status", bytes.NewBuffer(statusBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	req, _ = http.NewRequest("GET", "/works/export?search=balance", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	f, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
	require.NoError(t, err)
	defer f.Close()
	rows, err := f.GetRows("Trabajos")
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(rows), 2)
	assert.Equal(t, "Balance", rows[1][2])

	// Deleting a work archives it: hidden from the normal list, visible in the
	// discreet deleted list with its deletion timestamp.
	req, _ = http.NewRequest("DELETE", "/works/"+strconv.Itoa(int(created.Work.ID)), nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	workPath := "/contacts/" + strconv.Itoa(int(contact.ID)) + "/works"
	req, _ = http.NewRequest("GET", workPath, nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
	assert.EqualValues(t, 0, list.Total)

	req, _ = http.NewRequest("GET", workPath+"?deleted=true", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	var deleted struct {
		Works []struct {
			ID        uint   `json:"ID"`
			DeletedAt string `json:"DeletedAt"`
		} `json:"works"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &deleted))
	require.Len(t, deleted.Works, 1)
	assert.Equal(t, created.Work.ID, deleted.Works[0].ID)
	assert.NotEmpty(t, deleted.Works[0].DeletedAt)
}
