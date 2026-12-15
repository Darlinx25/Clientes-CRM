package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/xuri/excelize/v2"
	"meerkat/middleware"
	"meerkat/models"
	"meerkat/services"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetContactNotes(t *testing.T) {
	db, router := setupRouter()

	var user models.User
	db.First(&user)

	router.GET("/contacts/:id/notes", GetNotesForContact)

	// Create a contact
	contact := models.Contact{
		UserID:    user.ID,
		Firstname: "John",
		Lastname:  "Doe",
	}
	db.Create(&contact)

	// Create some notes for the contact
	note1 := models.Note{UserID: user.ID, Content: "First note", Date: time.Now(), ContactID: &contact.ID}
	note2 := models.Note{UserID: user.ID, Content: "Second note", Date: time.Now(), ContactID: &contact.ID}
	db.Create(&note1)
	db.Create(&note2)

	// Make the request to get notes for the contact
	req, _ := http.NewRequest("GET", "/contacts/"+strconv.Itoa(int(contact.ID))+"/notes", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var responseBody struct {
		Notes []models.Note `json:"notes"`
		Total int64         `json:"total"`
		Page  int           `json:"page"`
		Limit int           `json:"limit"`
	}
	json.Unmarshal(w.Body.Bytes(), &responseBody)

	// Assert that the notes returned belong to the contact
	assert.Len(t, responseBody.Notes, 2)
	// Notes are ordered by date DESC, id DESC, so the later note comes first.
	assert.Equal(t, note2.Content, responseBody.Notes[0].Content)
	assert.Equal(t, note1.Content, responseBody.Notes[1].Content)
	assert.EqualValues(t, 2, responseBody.Total)
	assert.Equal(t, 1, responseBody.Page)
	assert.Equal(t, 25, responseBody.Limit)
}

func TestGetContactNotesPaginationAndFilters(t *testing.T) {
	db, router := setupRouter()

	var user models.User
	db.First(&user)

	router.GET("/contacts/:id/notes", GetNotesForContact)

	contact := models.Contact{
		UserID:    user.ID,
		Firstname: "Filter",
		Lastname:  "Me",
	}
	db.Create(&contact)

	base := time.Now()
	for i := 0; i < 8; i++ {
		db.Create(&models.Note{
			UserID:    user.ID,
			Content:   fmt.Sprintf("note number %d", i),
			Date:      base.Add(-time.Duration(i) * 24 * time.Hour),
			ContactID: &contact.ID,
		})
	}

	// First page of 5 returns the 5 most recent notes plus the total.
	req, _ := http.NewRequest("GET", fmt.Sprintf("/contacts/%d/notes?page=1&limit=5", contact.ID), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	var page1 struct {
		Notes []models.Note `json:"notes"`
		Total int64         `json:"total"`
		Page  int           `json:"page"`
		Limit int           `json:"limit"`
	}
	json.Unmarshal(w.Body.Bytes(), &page1)
	assert.Len(t, page1.Notes, 5)
	assert.EqualValues(t, 8, page1.Total)
	assert.Equal(t, 1, page1.Page)
	assert.Equal(t, 5, page1.Limit)

	// Search narrows to a single note; the date window excludes older notes.
	req2, _ := http.NewRequest("GET", fmt.Sprintf("/contacts/%d/notes?search=number%%205&fromDate=%s", contact.ID, base.Add(-5*24*time.Hour).Format("2006-01-02")), nil)
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)
	assert.Equal(t, http.StatusOK, w2.Code)

	var searchResult struct {
		Notes []models.Note `json:"notes"`
		Total int64         `json:"total"`
	}
	json.Unmarshal(w2.Body.Bytes(), &searchResult)
	assert.Len(t, searchResult.Notes, 1)
	assert.EqualValues(t, 1, searchResult.Total)
}

func TestCreateContactNote(t *testing.T) {
	db, router := setupRouter()

	var user models.User
	db.First(&user)

	router.POST("/contacts/:id/notes", withValidated(func() any { return &models.NoteInput{} }), CreateNote)

	// Create a contact
	contact := models.Contact{
		UserID:    user.ID,
		Firstname: "Jane",
		Lastname:  "Smith",
	}
	db.Create(&contact)

	// Create a note
	now := time.Now()
	newNote := models.NoteInput{
		Content:   "This is a new note.",
		Date:      now,
		ContactID: &contact.ID,
	}

	jsonValue, _ := json.Marshal(newNote)

	req, _ := http.NewRequest("POST", "/contacts/"+strconv.Itoa(int(contact.ID))+"/notes", bytes.NewBuffer(jsonValue))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var responseBody map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &responseBody)
	assert.Equal(t, "Note created successfully", responseBody["message"])
}

func TestGetNote(t *testing.T) {
	db, router := setupRouter()

	var user models.User
	db.First(&user)

	router.GET("/notes/:id", GetNote)

	// Create a note
	note := models.Note{
		UserID:  user.ID,
		Content: "Note for retrieval.",
	}
	db.Create(&note)

	// Make the request to get the note by ID
	req, _ := http.NewRequest("GET", "/notes/"+strconv.Itoa(int(note.ID)), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var responseBody models.Note
	json.Unmarshal(w.Body.Bytes(), &responseBody)
	assert.Equal(t, note.Content, responseBody.Content)
}

func TestGetNotes(t *testing.T) {
	db, router := setupRouter()

	var user models.User
	db.First(&user)

	router.GET("/notes", GetUnassignedNotes)

	// Create some unassigned notes
	notes := []models.Note{
		{UserID: user.ID, Content: "Unassigned Note 1"},
		{UserID: user.ID, Content: "Unassigned Note 2"},
	}
	db.Create(&notes)

	// Make the request to get unassigned notes
	req, _ := http.NewRequest("GET", "/notes", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var responseBody map[string]any
	json.Unmarshal(w.Body.Bytes(), &responseBody)

	noteItems, ok := responseBody["notes"].([]any)
	if !ok {
		t.Fatalf("expected notes array in response")
	}
	assert.Len(t, noteItems, 2)
	assert.EqualValues(t, 2, responseBody["total"])
	assert.EqualValues(t, 1, responseBody["page"])
}

func TestGetNotesSearch(t *testing.T) {
	db, router := setupRouter()

	var user models.User
	db.First(&user)

	router.GET("/notes", GetUnassignedNotes)

	db.Create(&models.Note{UserID: user.ID, Content: "Call Alice"})
	db.Create(&models.Note{UserID: user.ID, Content: "Call Bob"})

	req, _ := http.NewRequest("GET", "/notes?search=alice", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var responseBody map[string]any
	json.Unmarshal(w.Body.Bytes(), &responseBody)

	noteItems, ok := responseBody["notes"].([]any)
	if !ok {
		t.Fatalf("expected notes array in response")
	}
	assert.Len(t, noteItems, 1)
	assert.EqualValues(t, 1, responseBody["total"])
}

func TestCreateNote(t *testing.T) {
	db, router := setupRouter()

	var user models.User
	db.First(&user)

	router.POST("/notes", withValidated(func() any { return &models.NoteInput{} }), CreateUnassignedNote)

	contact := models.Contact{
		UserID:    user.ID,
		Firstname: "Standalone",
		Lastname:  "Owner",
	}
	db.Create(&contact)

	// Create a note
	noteDate := time.Now()
	newNote := models.NoteInput{
		Content:   "This is a standalone note.",
		Date:      noteDate,
		ContactID: &contact.ID,
	}

	jsonValue, _ := json.Marshal(newNote)

	req, _ := http.NewRequest("POST", "/notes", bytes.NewBuffer(jsonValue))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var responseBody map[string]any
	json.Unmarshal(w.Body.Bytes(), &responseBody)
	assert.Equal(t, "Note created successfully", responseBody["message"])
}

func TestCreateUnassignedNoteWithoutContactID(t *testing.T) {
	_, router := setupRouter()

	router.POST("/notes", middleware.ValidateJSONMiddleware(&models.NoteInput{}), CreateUnassignedNote)

	noteDate := time.Now()
	newNote := models.NoteInput{
		Content: "This is a floating note without a contact or company.",
		Date:    noteDate,
	}

	jsonValue, _ := json.Marshal(newNote)

	req, _ := http.NewRequest("POST", "/notes", bytes.NewBuffer(jsonValue))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateNoteWithCompany(t *testing.T) {
	db, router := setupRouter()

	var user models.User
	db.First(&user)

	router.POST("/notes", middleware.ValidateJSONMiddleware(&models.NoteInput{}), CreateUnassignedNote)

	contact := models.Contact{
		UserID:    user.ID,
		Firstname: "Empresa",
		Lastname:  "Owner",
	}
	db.Create(&contact)

	company := models.Company{
		ContactID:     contact.ID,
		CompanyNumber: "123456",
	}
	db.Create(&company)

	noteDate := time.Now()
	newNote := models.NoteInput{
		Content:   "Nota ligada a una empresa.",
		Date:      noteDate,
		CompanyID: &company.ID,
	}

	jsonValue, _ := json.Marshal(newNote)

	req, _ := http.NewRequest("POST", "/notes", bytes.NewBuffer(jsonValue))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response struct {
		Message string      `json:"message"`
		Note    models.Note `json:"note"`
	}
	json.Unmarshal(w.Body.Bytes(), &response)

	assert.Equal(t, "Note created successfully", response.Message)
	assert.NotNil(t, response.Note.CompanyID)
	assert.Equal(t, company.ID, *response.Note.CompanyID)
}

func TestUpdateNote(t *testing.T) {
	db, router := setupRouter()

	var user models.User
	db.First(&user)

	router.PUT("/notes/:id", withValidated(func() any { return &models.NoteInput{} }), UpdateNote)
	router.GET("/notes/:id", GetNote)

	// Seed a contact to satisfy validation and ownership checks.
	contact := models.Contact{
		UserID:    user.ID,
		Firstname: "Linked",
		Lastname:  "Contact",
	}
	db.Create(&contact)

	// Create a note
	note := models.Note{
		UserID:    user.ID,
		Content:   "Original note content.",
		Date:      time.Now(),
		ContactID: &contact.ID,
	}
	db.Create(&note)

	// Update the note
	updatedNote := models.NoteInput{
		Content:   "Updated note content.",
		Date:      time.Now().Add(time.Hour),
		ContactID: &contact.ID,
	}
	jsonValue, _ := json.Marshal(updatedNote)

	req, _ := http.NewRequest("PUT", "/notes/"+strconv.Itoa(int(note.ID)), bytes.NewBuffer(jsonValue))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var responseBody map[string]any
	json.Unmarshal(w.Body.Bytes(), &responseBody)
	assert.Equal(t, "Note updated successfully", responseBody["message"])

	// Fetch the note back to verify changes
	fetchReq, _ := http.NewRequest("GET", "/notes/"+strconv.Itoa(int(note.ID)), nil)
	fetchW := httptest.NewRecorder()
	router.ServeHTTP(fetchW, fetchReq)

	var fetchedNote models.Note
	json.Unmarshal(fetchW.Body.Bytes(), &fetchedNote)

	assert.Equal(t, updatedNote.Content, fetchedNote.Content)
}

func TestDeleteNote(t *testing.T) {
	db, router := setupRouter()

	var user models.User
	db.First(&user)

	router.DELETE("/notes/:id", DeleteNote)

	// Create a note
	note := models.Note{
		UserID:  user.ID,
		Content: "Note to be deleted.",
	}
	db.Create(&note)

	// Make the request to delete the note
	req, _ := http.NewRequest("DELETE", "/notes/"+strconv.Itoa(int(note.ID)), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var responseBody map[string]string
	json.Unmarshal(w.Body.Bytes(), &responseBody)
	assert.Equal(t, "Note deleted", responseBody["message"])
}

func TestUpdateNoteBillingStatusPermissions(t *testing.T) {
	tests := []struct {
		name       string
		isAdmin    bool
		canManage  bool
		wantStatus int
	}{
		{name: "admin can change", isAdmin: true, wantStatus: http.StatusOK},
		{name: "permitted user can change", canManage: true, wantStatus: http.StatusOK},
		{name: "regular user is forbidden", wantStatus: http.StatusForbidden},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, router := setupRouter()
			var user models.User
			db.First(&user)
			user.IsAdmin = tt.isAdmin
			user.CanManageNoteBilling = tt.canManage
			db.Save(&user)

			note := models.Note{UserID: user.ID, Content: "billing test", Date: time.Now(), BillingStatus: "pending"}
			db.Create(&note)
			router.PATCH("/notes/:id/billing-status", middleware.ValidateJSONMiddleware(&models.NoteBillingStatusInput{}), UpdateNoteBillingStatus)

			req, _ := http.NewRequest("PATCH", fmt.Sprintf("/notes/%d/billing-status", note.ID), bytes.NewBufferString(`{"status":"invoiced"}`))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.wantStatus, w.Code)
			var stored models.Note
			db.First(&stored, note.ID)
			if tt.wantStatus == http.StatusOK {
				assert.Equal(t, "invoiced", stored.BillingStatus)
			} else {
				assert.Equal(t, "pending", stored.BillingStatus)
			}
		})
	}
}

func TestUpdateNoteBillingStatusRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		body       string
		wantStatus int
	}{
		{name: "invalid status", url: "/notes/1/billing-status", body: `{"status":"unknown"}`, wantStatus: http.StatusBadRequest},
		{name: "missing note", url: "/notes/999/billing-status", body: `{"status":"invoiced"}`, wantStatus: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, router := setupRouter()
			var user models.User
			db.First(&user)
			user.CanManageNoteBilling = true
			db.Save(&user)
			note := models.Note{UserID: user.ID, Content: "billing test", Date: time.Now(), BillingStatus: "pending"}
			db.Create(&note)

			router.PATCH("/notes/:id/billing-status", middleware.ValidateJSONMiddleware(&models.NoteBillingStatusInput{}), UpdateNoteBillingStatus)
			req, _ := http.NewRequest("PATCH", tt.url, bytes.NewBufferString(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			assert.Equal(t, tt.wantStatus, w.Code)

			var stored models.Note
			db.First(&stored, note.ID)
			assert.Equal(t, "pending", stored.BillingStatus)
		})
	}
}

func TestUpdateNoteDoesNotChangeBillingStatus(t *testing.T) {
	db, router := setupRouter()
	var user models.User
	db.First(&user)

	note := models.Note{UserID: user.ID, Content: "old", Date: time.Now(), BillingStatus: "invoiced"}
	db.Create(&note)

	router.PUT("/notes/:id", middleware.ValidateJSONMiddleware(&models.NoteInput{}), UpdateNote)
	body := fmt.Sprintf(`{"title":"new title","content":"new content","date":%q}`, time.Now().Format(time.RFC3339))
	req, _ := http.NewRequest("PUT", fmt.Sprintf("/notes/%d", note.ID), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	var stored models.Note
	db.First(&stored, note.ID)
	assert.Equal(t, "invoiced", stored.BillingStatus)
	assert.Equal(t, "new content", stored.Content)
}

func TestAdminCanGrantNoteBillingPermission(t *testing.T) {
	db, router := setupRouter()
	var admin models.User
	db.First(&admin)
	admin.IsAdmin = true
	db.Save(&admin)

	other := models.User{Username: "other", Password: "password123", Email: "other@example.com"}
	db.Create(&other)

	router.PATCH("/admin/users/:id", middleware.ValidateJSONMiddleware(&models.AdminUserUpdateInput{}), UpdateUser)
	req, _ := http.NewRequest("PATCH", fmt.Sprintf("/admin/users/%d", other.ID), bytes.NewBufferString(`{"can_manage_note_billing":true}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)

	var stored models.User
	db.First(&stored, other.ID)
	assert.True(t, stored.CanManageNoteBilling)
}

func TestExportNotesXLSX(t *testing.T) {
	db, router := setupRouter()
	require.NoError(t, db.AutoMigrate(&models.AppSetting{}))
	var user models.User
	db.First(&user)

	contact := models.Contact{UserID: user.ID, Firstname: "Ana", Lastname: "Perez"}
	require.NoError(t, db.Create(&contact).Error)
	note := models.Note{UserID: user.ID, ContactID: &contact.ID, Title: "Reunion", Content: "Detalle", Date: time.Now(), BillingStatus: "invoiced"}
	require.NoError(t, db.Create(&note).Error)
	other := models.Note{UserID: user.ID + 999, Title: "Otro", Content: "No", Date: time.Now()}
	require.NoError(t, db.Create(&other).Error)

	router.GET("/notes/export", ExportNotesXLSX)
	req, _ := http.NewRequest("GET", "/notes/export?search=Ana", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", w.Header().Get("Content-Type"))
	assert.Contains(t, w.Header().Get("Content-Disposition"), "notas-")
	assert.Contains(t, w.Header().Get("Content-Disposition"), ".xlsx")
	body := w.Body.Bytes()
	assert.Greater(t, len(body), 100)
	assert.Equal(t, []byte("PK"), body[:2])

	f, err := excelize.OpenReader(bytes.NewReader(body))
	require.NoError(t, err)
	defer f.Close()
	rows, err := f.GetRows("Notas")
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(rows), 2)
	assert.Equal(t, []string{"Fecha", "Cliente", "Título", "Descripción", "Estado de facturación"}, rows[0])
	assert.Equal(t, "Ana Perez", rows[1][1])
	assert.Equal(t, "Reunion", rows[1][2])
	assert.Equal(t, "Detalle", rows[1][3])
	assert.Equal(t, "Facturado", rows[1][4])
	flat := fmt.Sprint(rows)
	assert.NotContains(t, flat, "Otro")
}

func TestNoteBillingConfigEndpoints(t *testing.T) {
	db, router := setupRouter()
	require.NoError(t, db.AutoMigrate(&models.AppSetting{}))

	router.GET("/note-billing-config", GetNoteBillingConfig)
	router.PUT("/note-billing-config", middleware.ValidateJSONMiddleware(&services.NoteBillingConfig{}), UpdateNoteBillingConfig)

	getReq, _ := http.NewRequest("GET", "/note-billing-config", nil)
	getRec := httptest.NewRecorder()
	router.ServeHTTP(getRec, getReq)
	assert.Equal(t, http.StatusOK, getRec.Code)
	var cfg services.NoteBillingConfig
	require.NoError(t, json.Unmarshal(getRec.Body.Bytes(), &cfg))
	assert.Equal(t, "Pendiente de facturar", cfg.Pending.Label)

	cfg.Invoiced.Label = "Cobrado"
	body, err := json.Marshal(cfg)
	require.NoError(t, err)
	putReq, _ := http.NewRequest("PUT", "/note-billing-config", bytes.NewReader(body))
	putReq.Header.Set("Content-Type", "application/json")
	putRec := httptest.NewRecorder()
	router.ServeHTTP(putRec, putReq)
	assert.Equal(t, http.StatusOK, putRec.Code)

	stored, err := services.GetNoteBillingConfig(db)
	require.NoError(t, err)
	assert.Equal(t, "Cobrado", stored.Invoiced.Label)

	badReq, _ := http.NewRequest("PUT", "/note-billing-config", bytes.NewBufferString(`{"pending":{"label":"","color":"#f2c94c"},"not_invoiced":{"label":"x","color":"#9e9e9e"},"invoiced":{"label":"x","color":"#27ae60"}}`))
	badReq.Header.Set("Content-Type", "application/json")
	badRec := httptest.NewRecorder()
	router.ServeHTTP(badRec, badReq)
	assert.Equal(t, http.StatusBadRequest, badRec.Code)

	stored, err = services.GetNoteBillingConfig(db)
	require.NoError(t, err)
	assert.Equal(t, "Cobrado", stored.Invoiced.Label)
}
