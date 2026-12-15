package models

type WorkInput struct {
	Title     string `json:"title" validate:"max=200"`
	Content   string `json:"content" validate:"required,min=1,max=5000"`
	Date      string `json:"date" validate:"required"`
	ContactID uint   `json:"contact_id" validate:"required,gt=0"`
}
