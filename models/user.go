package models

type User struct {
	Base

	Name         string `gorm:"type:varchar(20);not null" json:"name" validate:"required,min=2,max=20"`
	Email        string `gorm:"type:varchar(255);not null;uniqueIndex" json:"email" validate:"required,email,max=255"`
	PasswordHash string `gorm:"type:varchar(255);not null" json:"-" validate:"-"`
}
