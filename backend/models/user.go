package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username                 string     `gorm:"unique" validate:"required,min=1,max=50,no_at_sign"`
	Password                 string     `validate:"required"`
	Email                    string     `gorm:"unique" validate:"required,email"`
	Language                 string     `gorm:"default:'es'" json:"language" validate:"omitempty,oneof=en de it es fr"`
	DateFormat               string     `gorm:"default:'eu'" json:"date_format" validate:"omitempty,oneof=eu us iso"`
	IsAdmin                  bool       `gorm:"default:false" json:"is_admin"`
	CanManageNoteBilling     bool       `gorm:"not null;default:false" json:"can_manage_note_billing"`
	PasswordResetTokenHash   *string    `gorm:"column:password_reset_token_hash"`
	PasswordResetExpiresAt   *time.Time `gorm:"column:password_reset_expires_at"`
	PasswordResetRequestedAt *time.Time `gorm:"column:password_reset_requested_at"`
	CustomFieldNames         []string   `gorm:"type:text;serializer:json" json:"custom_field_names"`
	EnabledContactFields     []string   `gorm:"type:text;serializer:json" json:"enabled_contact_fields"`
	OIDCSubject              *string    `gorm:"column:oidc_subject"`
	OIDCProvider             *string    `gorm:"column:oidc_provider"`
}
