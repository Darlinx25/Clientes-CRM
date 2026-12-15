package models

import (
	"time"

	"gorm.io/gorm"
)

// WorkItem represents a one-off job performed for a client (e.g. balance,
// severance calculation). It is intentionally separate from Note to avoid
// repurposing existing note data.
type WorkItem struct {
	gorm.Model
	UserID        uint      `gorm:"not null;index" json:"-"`
	ContactID     uint      `gorm:"not null;index" json:"contact_id" validate:"required,gt=0"`
	Contact       Contact   `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"contact,omitempty"`
	Title         string    `json:"title" validate:"max=200"`
	Content       string    `json:"content" validate:"required,min=1,max=5000"`
	Date          time.Time `json:"date" validate:"required"`
	BillingStatus string    `gorm:"not null;default:'pending'" json:"billing_status"`

	AuthorID   uint `gorm:"index;not null;default:0" json:"-"`
	EditedByID uint `gorm:"index;not null;default:0" json:"-"`

	AuthorName   string `gorm:"-" json:"author_name"`
	EditedByName string `gorm:"-" json:"edited_by_name"`

	OriginalTitle   string `gorm:"type:text" json:"original_title"`
	OriginalContent string `gorm:"type:text" json:"original_content"`
}

func (w *WorkItem) BeforeCreate(tx *gorm.DB) error {
	w.OriginalTitle = w.Title
	w.OriginalContent = w.Content
	return nil
}
