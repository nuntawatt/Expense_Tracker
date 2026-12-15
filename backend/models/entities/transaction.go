package models

import (
	"expense-tracker/models/enum"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Transaction struct {
	Base

	UserID          uuid.UUID            `gorm:"type:uuid;not null" json:"user_id"`
	CategoryID      uuid.UUID            `gorm:"type:uuid;not null" json:"category_id"`
	Type            enum.TransactionType `gorm:"type:varchar(20);not null" json:"type"`
	Amount          decimal.Decimal      `gorm:"type:numeric(19, 2);not null" json:"amount"`
	Description     *string              `gorm:"type:text" json:"description"`
	TransactionDate time.Time            `gorm:"not null" json:"transaction_date"`

	User     User     `gorm:"foreignKey:UserID" json:"-"`
	Category Category `gorm:"foreignKey:CategoryID" json:"-"`
	Slips    []Slip   `gorm:"foreignKey:TransactionID" json:"-"`
}
