package config

import (
	"fmt"
	"log"
	"src/golang_postgres/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connection() *gorm.DB {
	var err error
	dsn := "host=localhost user=rey password=rey dbname=golang_vitevue port=8090 sslmode=disable TimeZone=Asia/Shanghai"
	DB, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Println("Could not connect to Postgres database.")
	}

	fmt.Println("connected to postgres database.")

	DB.AutoMigrate(&models.User{})
	log.Print("Tables Created....")

	return DB
}
