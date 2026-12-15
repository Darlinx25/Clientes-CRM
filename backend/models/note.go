package models

import (
	"time"

	"gorm.io/gorm"
)

// Note struct to represent notes attached to a contact
type Note struct {
	gorm.Model
	UserID        uint      `gorm:"not null;index" json:"-"`
	Title         string    `json:"title" validate:"max=200"`
	Content       string    `json:"content" validate:"required,min=1,max=5000"`
	Date          time.Time `json:"date" validate:"required"`
	BillingStatus string    `gorm:"not null;default:'pending'" json:"billing_status"`
	ContactID     *uint     `json:"contact_id" validate:"omitempty,gt=0"`
	Contact       Contact   `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"contact,omitempty"`

	CompanyID *uint    `gorm:"index" json:"company_id"`
	Company   *Company `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;" json:"company,omitempty"`

	// UserID is the account the note belongs to (the shared owner in unified
	// deployments). AuthorID/EditedByID record the real users who created and
	// last edited the note, so author/editor names stay correct on shared data.
	AuthorID   uint `gorm:"index;not null;default:0" json:"-"`
	EditedByID uint `gorm:"index;not null;default:0" json:"-"`

	// AuthorName is the username of the user who created the note.
	// Not persisted (AuthorID is); filled at read time for display.
	AuthorName string `gorm:"-" json:"author_name"`

	// EditedByName is the username of the user who last edited the note.
	// Not persisted (EditedByID is); filled at read time. Empty when the note
	// has never been edited.
	EditedByName string `gorm:"-" json:"edited_by_name"`

	// OriginalTitle/OriginalContent keep the note's first-saved version so the
	// UI can show an "edited" state with the edit date and let the user view
	// the original. Set once on creation and never touched by updates.
	OriginalTitle   string `gorm:"type:text" json:"original_title"`
	OriginalContent string `gorm:"type:text" json:"original_content"`
}

// BeforeCreate snapshots the note's first-saved title/content as the original.
func (n *Note) BeforeCreate(tx *gorm.DB) error {
	n.OriginalTitle = n.Title
	n.OriginalContent = n.Content
	return nil
}
