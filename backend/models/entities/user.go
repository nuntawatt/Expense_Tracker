package models

import "expense-tracker/models/enum"

type User struct {
	Base

	Name         string    `gorm:"type:varchar(100);not null" json:"name"`
	Email        string    `gorm:"type:varchar(255);not null" json:"email"`
	PasswordHash string    `gorm:"type:varchar(255);not null" json:"-"`
	ProfileURL   *string   `gorm:"type:text" json:"profile_url"`
	Role         enum.Role `gorm:"type:varchar(20);not null;default:user" json:"role"`

	Categories   []Category    `gorm:"foreignKey:UserID" json:"-"`
	Transactions []Transaction `gorm:"foreignKey:UserID" json:"-"`
	Slips        []Slip        `gorm:"foreignKey:UserID" json:"-"`
}
