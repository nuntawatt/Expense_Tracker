package models

import (
	"expense-tracker/models/enum"
	"time"

	"github.com/google/uuid"
)

type Slip struct {
	Base

	UserID        uuid.UUID  `gorm:"type:uuid;not null" json:"user_id"`
	TransactionID *uuid.UUID `gorm:"type:uuid" json:"transaction_id"`
	FileURL       string     `gorm:"type:text;not null" json:"file_url"`
	DocumentType  string     `gorm:"type:varchar(30);not null" json:"document_type"`
	MimeType      string     `gorm:"type:varchar(100)" json:"mime_type"`

	Status         enum.SlipStatus `gorm:"type:varchar(20);not null;default:pending" json:"status"`
	OCRStatus      enum.OCRStatus  `gorm:"type:varchar(20);not null;default:pending" json:"ocr_status"`
	OCRProcessedAt *time.Time      `json:"ocr_processed_at"`
	OCRError       *string         `gorm:"type:text" json:"ocr_error"`

	User        User         `gorm:"foreignKey:UserID" json:"-"`
	Transaction *Transaction `gorm:"foreignKey:TransactionID" json:"-"`
}
