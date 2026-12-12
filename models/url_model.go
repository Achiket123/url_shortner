package models

import "gorm.io/gorm"

type UrlModel struct {
	gorm.Model
	User_id int    `json:"user_id" gorm:"user_id"`
	URLKey  string `json:"url_key" gorm:"url_key"`
	URL     string `json:"url" gorm:"url"`
}
