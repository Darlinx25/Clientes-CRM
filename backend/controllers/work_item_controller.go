package controllers

import (
	"bytes"
	"errors"
	"fmt"
	apperrors "meerkat/errors"
	"meerkat/logger"
	"meerkat/middleware"
	"meerkat/models"
	"meerkat/services"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

func fillWorkAuthors(c *gin.Context, works []models.WorkItem) {
	if len(works) == 0 {
		return
	}
	seen := make(map[uint]bool)
	ids := make([]uint, 0, len(works)*2)
	collect := func(id uint) {
		if id != 0 && !seen[id] {
			seen[id] = true
			ids = append(ids, id)
		}
	}
	for _, w := range works {
		if w.AuthorID != 0 {
			collect(w.AuthorID)
		} else {
			collect(w.UserID)
		}
		collect(w.EditedByID)
	}
	if len(ids) == 0 {
		return
	}
	db := c.MustGet("db").(*gorm.DB)
	var users []models.User
	if err := db.Select("id", "username").Where("id IN ?", ids).Find(&users).Error; err != nil {
		return
	}
	byID := make(map[uint]string, len(users))
	for _, u := range users {
		byID[u.ID] = u.Username
	}
	for i := range works {
		if works[i].AuthorID != 0 {
			works[i].AuthorName = byID[works[i].AuthorID]
		} else {
			works[i].AuthorName = byID[works[i].UserID]
		}
		if works[i].EditedByID != 0 {
			works[i].EditedByName = byID[works[i].EditedByID]
		}
	}
}

func workSearchQuery(base *gorm.DB, search, fromDateStr, toDateStr string) *gorm.DB {
	if fromDateStr != "" {
		if fromDate, err := time.Parse("2006-01-02", fromDateStr); err == nil {
			base = base.Where("work_items.date >= ?", fromDate)
		}
	}
	if toDateStr != "" {
		if toDate, err := time.Parse("2006-01-02", toDateStr); err == nil {
			toDate = toDate.AddDate(0, 0, 1)
			base = base.Where("work_items.date < ?", toDate)
		}
	}
	search = strings.ToLower(strings.TrimSpace(search))
	if search != "" {
		like := "%" + foldTerm(search) + "%"
		base = base.Joins("LEFT JOIN contacts ON contacts.id = work_items.contact_id").
			Where("("+accentFoldExpr("work_items.title")+" LIKE ? OR "+accentFoldExpr("work_items.content")+" LIKE ? OR "+accentFoldExpr("contacts.firstname")+" LIKE ? OR "+accentFoldExpr("contacts.lastname")+" LIKE ? OR "+accentFoldExpr("(contacts.firstname || ' ' || contacts.lastname)")+" LIKE ?)", like, like, like, like, like)
	}
	return base
}

func preloadWorkContact(db *gorm.DB, userID uint) *gorm.DB {
	return db.Preload("Contact", func(db *gorm.DB) *gorm.DB { return db.Where("user_id = ?", userID) })
}

func CreateWorkItem(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	input, appErr := middleware.GetValidated[models.WorkInput](c)
	if appErr != nil {
		apperrors.AbortWithError(c, appErr)
		return
	}
	var contact models.Contact
	if err := db.Where("user_id = ?", userID).First(&contact, input.ContactID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apperrors.AbortWithError(c, apperrors.ErrNotFound("Contact").WithDetails("id", input.ContactID))
		} else {
			apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to retrieve contact").WithError(err))
		}
		return
	}
	date, err := time.Parse(time.RFC3339, input.Date)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.ErrInvalidInput("date", "Invalid date format"))
		return
	}
	work := models.WorkItem{
		UserID:    userID,
		AuthorID:  sessionUserIDOrZero(c),
		ContactID: contact.ID,
		Title:     input.Title,
		Content:   input.Content,
		Date:      date,
	}
	if err := db.Create(&work).Error; err != nil {
		logger.FromContext(c).Error().Err(err).Msg("Error saving work item")
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to save work").WithError(err))
		return
	}
	if username, ok := c.Get("username"); ok {
		if name, isStr := username.(string); isStr {
			work.AuthorName = name
		}
	}
	work.Contact = contact
	c.JSON(http.StatusCreated, gin.H{"message": "Work created successfully", "work": work})
}

func GetWorkItem(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var work models.WorkItem
	if err := preloadWorkContact(db, userID).Where("user_id = ?", userID).First(&work, c.Param("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apperrors.AbortWithError(c, apperrors.ErrNotFound("Work").WithDetails("id", c.Param("id")))
		} else {
			apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to retrieve work").WithError(err))
		}
		return
	}
	fillWorkAuthors(c, []models.WorkItem{work})
	c.JSON(http.StatusOK, work)
}

func GetAllWorkItems(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	pagination := GetPaginationParams(c)
	base := workSearchQuery(db.Model(&models.WorkItem{}).Where("work_items.user_id = ?", userID), c.Query("search"), c.Query("fromDate"), c.Query("toDate"))

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to count works").WithError(err))
		return
	}
	var works []models.WorkItem
	if err := preloadWorkContact(base.Session(&gorm.Session{}), userID).
		Order("work_items.date DESC, work_items.id DESC").
		Limit(pagination.Limit).Offset(pagination.Offset).Find(&works).Error; err != nil {
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to retrieve works").WithError(err))
		return
	}
	fillWorkAuthors(c, works)
	c.JSON(http.StatusOK, gin.H{"works": works, "total": total, "page": pagination.Page, "limit": pagination.Limit})
}

func GetWorksForContact(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var contact models.Contact
	if err := db.Where("user_id = ?", userID).First(&contact, c.Param("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apperrors.AbortWithError(c, apperrors.ErrNotFound("Contact").WithDetails("id", c.Param("id")))
		} else {
			apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to retrieve contact").WithError(err))
		}
		return
	}
	// Deleted works are listed separately so the normal list stays clean while
	// the client detail can still audit archived work.
	if c.Query("deleted") == "true" {
		var works []models.WorkItem
		if err := db.Unscoped().
			Where("work_items.user_id = ? AND work_items.contact_id = ? AND work_items.deleted_at IS NOT NULL", userID, contact.ID).
			Order("work_items.date DESC, work_items.id DESC").
			Find(&works).Error; err != nil {
			apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to retrieve deleted works").WithError(err))
			return
		}
		fillWorkAuthors(c, works)
		c.JSON(http.StatusOK, gin.H{"works": works})
		return
	}

	pagination := GetPaginationParams(c)
	base := workSearchQuery(db.Model(&models.WorkItem{}).Where("work_items.user_id = ? AND work_items.contact_id = ?", userID, contact.ID), c.Query("search"), c.Query("fromDate"), c.Query("toDate"))
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to count works").WithError(err))
		return
	}
	var works []models.WorkItem
	if err := preloadWorkContact(base.Session(&gorm.Session{}), userID).
		Order("work_items.date DESC, work_items.id DESC").
		Limit(pagination.Limit).Offset(pagination.Offset).Find(&works).Error; err != nil {
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to retrieve works").WithError(err))
		return
	}
	fillWorkAuthors(c, works)
	c.JSON(http.StatusOK, gin.H{"works": works, "total": total, "page": pagination.Page, "limit": pagination.Limit})
}

func UpdateWorkItem(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var work models.WorkItem
	if err := db.Where("user_id = ?", userID).First(&work, c.Param("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apperrors.AbortWithError(c, apperrors.ErrNotFound("Work").WithDetails("id", c.Param("id")))
		} else {
			apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to retrieve work").WithError(err))
		}
		return
	}
	input, appErr := middleware.GetValidated[models.WorkInput](c)
	if appErr != nil {
		apperrors.AbortWithError(c, appErr)
		return
	}
	var contact models.Contact
	if err := db.Where("user_id = ?", userID).First(&contact, input.ContactID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apperrors.AbortWithError(c, apperrors.ErrNotFound("Contact").WithDetails("id", input.ContactID))
		} else {
			apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to retrieve contact").WithError(err))
		}
		return
	}
	date, err := time.Parse(time.RFC3339, input.Date)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.ErrInvalidInput("date", "Invalid date format"))
		return
	}
	work.Title = input.Title
	work.Content = input.Content
	work.Date = date
	work.ContactID = contact.ID
	if editorID, ok := sessionUserID(c); ok {
		work.EditedByID = editorID
	}
	if err := db.Save(&work).Error; err != nil {
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to update work").WithError(err))
		return
	}
	work.Contact = contact
	fillWorkAuthors(c, []models.WorkItem{work})
	c.JSON(http.StatusOK, gin.H{"message": "Work updated successfully", "work": work})
}

func DeleteWorkItem(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var work models.WorkItem
	if err := db.Where("user_id = ?", userID).First(&work, c.Param("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apperrors.AbortWithError(c, apperrors.ErrNotFound("Work").WithDetails("id", c.Param("id")))
		} else {
			apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to retrieve work").WithError(err))
		}
		return
	}
	if err := db.Delete(&work).Error; err != nil {
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to delete work").WithError(err))
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Work deleted"})
}

func canManageBilling(c *gin.Context, db *gorm.DB) bool {
	userID, ok := currentUserID(c)
	if !ok {
		return false
	}
	var user models.User
	if err := db.Select("id", "is_admin", "can_manage_note_billing").First(&user, userID).Error; err != nil {
		return false
	}
	return user.IsAdmin || user.CanManageNoteBilling
}

func UpdateWorkItemBillingStatus(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	if !canManageBilling(c, db) {
		apperrors.AbortWithError(c, apperrors.ErrForbidden("You do not have permission to change billing status"))
		return
	}
	var work models.WorkItem
	if err := db.Where("user_id = ?", userID).First(&work, c.Param("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apperrors.AbortWithError(c, apperrors.ErrNotFound("Work").WithDetails("id", c.Param("id")))
		} else {
			apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to retrieve work").WithError(err))
		}
		return
	}
	input, appErr := middleware.GetValidated[models.NoteBillingStatusInput](c)
	if appErr != nil {
		apperrors.AbortWithError(c, appErr)
		return
	}
	if !services.IsValidNoteBillingStatus(input.Status) {
		apperrors.AbortWithError(c, apperrors.ErrInvalidInput("status", "Invalid billing status"))
		return
	}
	work.BillingStatus = input.Status
	if err := db.Model(&work).Update("billing_status", input.Status).Error; err != nil {
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to update billing status").WithError(err))
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Billing status updated", "work": work})
}

func exportWorksXLSXInternal(c *gin.Context, works []models.WorkItem, filenamePrefix string) {
	db := c.MustGet("db").(*gorm.DB)
	cfg, err := services.GetNoteBillingConfig(db)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to load note billing settings").WithError(err))
		return
	}
	statusLabel := func(status string) string {
		switch status {
		case "not_invoiced":
			return cfg.NotInvoiced.Label
		case "invoiced":
			return cfg.Invoiced.Label
		default:
			return cfg.Pending.Label
		}
	}
	f := excelize.NewFile()
	sheet := "Trabajos"
	f.SetSheetName("Sheet1", sheet)
	headers := []string{"Fecha", "Cliente", "Trabajo", "Descripción", "Registrado por", "Estado de facturación"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheet, cell, h)
	}
	headerStyle, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	f.SetCellStyle(sheet, "A1", "F1", headerStyle)
	f.SetColWidth(sheet, "A", "A", 14)
	f.SetColWidth(sheet, "B", "B", 28)
	f.SetColWidth(sheet, "C", "C", 34)
	f.SetColWidth(sheet, "D", "D", 55)
	f.SetColWidth(sheet, "E", "E", 20)
	f.SetColWidth(sheet, "F", "F", 22)
	wrapStyle, _ := f.NewStyle(&excelize.Style{Alignment: &excelize.Alignment{WrapText: true, Vertical: "top"}})
	for i, w := range works {
		row := i + 2
		client := strings.TrimSpace(w.Contact.Firstname + " " + w.Contact.Lastname)
		values := []interface{}{w.Date.Format("2006-01-02"), client, w.Title, w.Content, w.AuthorName, statusLabel(w.BillingStatus)}
		for col, v := range values {
			cell, _ := excelize.CoordinatesToCellName(col+1, row)
			f.SetCellValue(sheet, cell, v)
		}
		f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("F%d", row), wrapStyle)
	}
	f.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		_ = f.Close()
		apperrors.AbortWithError(c, apperrors.ErrInternal("Failed to generate works export").WithError(err))
		return
	}
	_ = f.Close()
	filename := fmt.Sprintf("%s-%s.xlsx", filenamePrefix, time.Now().Format("2006-01-02"))
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
	c.Data(http.StatusOK, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
}

func ExportWorkItemsXLSX(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	base := workSearchQuery(db.Model(&models.WorkItem{}).Where("work_items.user_id = ?", userID), c.Query("search"), c.Query("fromDate"), c.Query("toDate"))
	var works []models.WorkItem
	if err := preloadWorkContact(base.Session(&gorm.Session{}), userID).Order("work_items.date DESC, work_items.id DESC").Find(&works).Error; err != nil {
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to retrieve works").WithError(err))
		return
	}
	fillWorkAuthors(c, works)
	exportWorksXLSXInternal(c, works, "trabajos")
}

func ExportContactWorkItemsXLSX(c *gin.Context) {
	db := c.MustGet("db").(*gorm.DB)
	userID, ok := currentUserID(c)
	if !ok {
		return
	}
	var contact models.Contact
	if err := db.Where("user_id = ?", userID).First(&contact, c.Param("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			apperrors.AbortWithError(c, apperrors.ErrNotFound("Contact").WithDetails("id", c.Param("id")))
		} else {
			apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to retrieve contact").WithError(err))
		}
		return
	}
	base := workSearchQuery(db.Model(&models.WorkItem{}).Where("work_items.user_id = ? AND work_items.contact_id = ?", userID, contact.ID), c.Query("search"), c.Query("fromDate"), c.Query("toDate"))
	var works []models.WorkItem
	if err := preloadWorkContact(base.Session(&gorm.Session{}), userID).Order("work_items.date DESC, work_items.id DESC").Find(&works).Error; err != nil {
		apperrors.AbortWithError(c, apperrors.ErrDatabase("Failed to retrieve works").WithError(err))
		return
	}
	fillWorkAuthors(c, works)
	exportWorksXLSXInternal(c, works, "trabajos-cliente")
}
