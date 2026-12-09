package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

type Slip struct {
	Base

	UserID        uuid.UUID  `gorm:"type:uuid;not null" json:"user_id"`
	TransactionID *uuid.UUID `gorm:"type:uuid" json:"transaction_id"`
	FileURL       string     `gorm:"type:text;not null" json:"file_url"`
	Status        SlipStatus `gorm:"type:varchar(20);not null;default:pending" json:"status"`

	OCRStatus      OCRStatus      `gorm:"type:varchar(20);not null;default:pending" json:"ocr_status"`
	OCRText        *string        `gorm:"type:text" json:"ocr_text"`
	OCRData        datatypes.JSON `gorm:"type:jsonb" json:"ocr_data"`
	OCRProcessedAt *time.Time     `json:"ocr_processed_at"`
	OCRError       *string        `gorm:"type:text" json:"ocr_error"`

	User        User         `gorm:"foreignKey:UserID" json:"-"`
	Transaction *Transaction `gorm:"foreignKey:TransactionID" json:"-"`
}
