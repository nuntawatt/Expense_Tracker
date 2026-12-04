package models

type User struct {
	Base

	Name         string  `gorm:"type:varchar(20);not null" json:"name"`
	Email        string  `gorm:"type:varchar(255);not null;uniqueIndex" json:"email"`
	PasswordHash string  `gorm:"type:varchar(255);not null" json:"-"`
	ProfileURL   *string `gorm:"type:text" json:"profile_url"`

	Categories  []Category    `gorm:"foreignKey:UserID" json:"-"`
	Transacions []Transaction `gorm:"foreignKey:UserID" json:"-"`
	Slips       []Slip        `gorm:"foreignKey:UserID" json:"-"`
}
