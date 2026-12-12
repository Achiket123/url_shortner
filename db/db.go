package db

import (
	"fmt"
	"os"
	"url_shortner/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func OpenConnection() error {
	HOST := os.Getenv("host")
	PASSWORD := os.Getenv("password")
	DATABASE := os.Getenv("database")
	USER := os.Getenv("user")
	PORT := os.Getenv("port")
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Kolkata", HOST, PORT, USER, PASSWORD, DATABASE)
	db, err := gorm.Open(postgres.Open(dsn))
	if err != nil {
		return err
	}
	DB = db
	return nil
}

func Migrations() {
	if err := DB.AutoMigrate(&models.UrlModel{}); err != nil {
		panic(err)
	}
	if err := DB.AutoMigrate(&models.UserModel{}); err != nil {
		panic(err)
	}
}
