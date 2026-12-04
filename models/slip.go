package models

import "github.com/google/uuid"

type Slip struct {
	Base

	UserID             uuid.UUID  `gorm:"type:uuid;not null" json:"user_id"`
	TransactionID      *uuid.UUID `gorm:"type:uuid" json:"transaction_id"`
	FileURL            string     `gorm:"type:text;not null" json:"file_url"`
	VerificationStatus SlipStatus `gorm:"type:varchar(20);not null;default:pending" json:"verification_status"`

	User        User         `gorm:"foreignKey:UserID" json:"-"`
	Transaction *Transaction `gorm:"foreignKey:TransactionID" json:"-"`
}
