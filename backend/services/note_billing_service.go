package services

import (
	"encoding/json"
	"fmt"
	"meerkat/models"
	"regexp"
	"strings"

	"gorm.io/gorm"
)

const noteBillingSettingKey = "note_billing_status_config"

const (
	NoteBillingPending     = "pending"
	NoteBillingNotInvoiced = "not_invoiced"
	NoteBillingInvoiced    = "invoiced"
)

var noteBillingStatuses = map[string]bool{
	NoteBillingPending:     true,
	NoteBillingNotInvoiced: true,
	NoteBillingInvoiced:    true,
}

var noteBillingColorRe = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

// NoteBillingOption is the admin-editable label/color for one billing status.
type NoteBillingOption struct {
	Label string `json:"label"`
	Color string `json:"color"`
}

// NoteBillingConfig holds the three fixed statuses shown on notes.
type NoteBillingConfig struct {
	Pending     NoteBillingOption `json:"pending"`
	NotInvoiced NoteBillingOption `json:"not_invoiced"`
	Invoiced    NoteBillingOption `json:"invoiced"`
}

// DefaultNoteBillingConfig returns the product defaults. Pending is yellow,
// not invoiced is grey and invoiced is green.
func DefaultNoteBillingConfig() NoteBillingConfig {
	return NoteBillingConfig{
		Pending:     NoteBillingOption{Label: "Pendiente de facturar", Color: "#f2c94c"},
		NotInvoiced: NoteBillingOption{Label: "No se factura", Color: "#9e9e9e"},
		Invoiced:    NoteBillingOption{Label: "Facturado", Color: "#27ae60"},
	}
}

// GetNoteBillingConfig reads the admin configuration, falling back to product
// defaults for a new database or an invalid stored value.
func GetNoteBillingConfig(db *gorm.DB) (NoteBillingConfig, error) {
	cfg := DefaultNoteBillingConfig()
	var row models.AppSetting
	if err := db.Where("key = ?", noteBillingSettingKey).First(&row).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return cfg, nil
		}
		return cfg, err
	}
	var stored NoteBillingConfig
	if err := json.Unmarshal([]byte(row.Value), &stored); err != nil {
		return cfg, nil
	}
	if err := validateNoteBillingConfig(stored); err != nil {
		return cfg, nil
	}
	return stored, nil
}

// SaveNoteBillingConfig validates and persists all three options as one JSON
// app setting, so a rejected update never leaves a partially changed config.
func SaveNoteBillingConfig(db *gorm.DB, cfg NoteBillingConfig) error {
	if err := validateNoteBillingConfig(cfg); err != nil {
		return err
	}
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return setSetting(db, noteBillingSettingKey, string(raw))
}

// IsValidNoteBillingStatus reports whether status is one of the fixed values.
func IsValidNoteBillingStatus(status string) bool {
	return noteBillingStatuses[status]
}

func validateNoteBillingConfig(cfg NoteBillingConfig) error {
	opts := map[string]NoteBillingOption{
		"pending":      cfg.Pending,
		"not_invoiced": cfg.NotInvoiced,
		"invoiced":     cfg.Invoiced,
	}
	for field, opt := range opts {
		label := strings.TrimSpace(opt.Label)
		if label == "" || len(label) > 80 {
			return &ConfigValidationError{Field: field + ".label", Err: fmt.Errorf("la etiqueta debe tener entre 1 y 80 caracteres")}
		}
		color := strings.TrimSpace(opt.Color)
		if !noteBillingColorRe.MatchString(color) {
			return &ConfigValidationError{Field: field + ".color", Err: fmt.Errorf("el color debe estar en formato #RRGGBB")}
		}
	}
	return nil
}
