package models

import (
	"expense-tracker/models/enum"

	"github.com/google/uuid"
)

type Category struct {
	Base

	UserID    uuid.UUID            `gorm:"type:uuid;not null" json:"user_id"`
	Name      string               `gorm:"type:varchar(100);not null" json:"name"`
	Type      enum.TransactionType `gorm:"type:varchar(20);not null" json:"type"`
	IsDefault bool                 `gorm:"not null;default:false" json:"is_default"`

	User         User          `gorm:"foreignKey:UserID" json:"-"`
	Transactions []Transaction `gorm:"foreignKey:CategoryID" json:"-"`
}
