package models

import (
	_ "time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Name        string `gorm:"size:100;not null" json:"name"`
	Email       string `gorm:"uniqueIndex;not null" json:"email"`
	Password    string `gorm:"not null" json:"-"`
	PhoneNumber string `gorm:"uniqueIndex" json:"phone_number"`
	Role        string `gorm:"default:user" json:"role"`
	IsActive    bool   `gorm:"default:true" json:"is_active"`

	Tasks []Task `gorm:"foreignKey:UserID" json:"tasks,omitempty"`
}

func (u *User) GetInfo() {
	// UserData := map[string]string{}
	// return
}
