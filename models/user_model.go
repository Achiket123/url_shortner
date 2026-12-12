package models

import "gorm.io/gorm"

type UserModel struct {
	gorm.Model
	FirstName string `json:"first_name" gorm:"first_name"`
	LastName  string `json:"last_name" gorm:"last_name"`
	Email     string `json:"email" gorm:"email;index;unique;not null"`
	Password  string `gorm:"password"`
}
