package config

import (
	"log"
	"task-manage-back/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	dsn := "host=localhost user=postgres password=Ernur_06 dbname=trello_db port=5432 sslmode=disable"
	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Ошибка подключения к БД: ", err)
	}

	err = database.AutoMigrate(&models.User{}, &models.Board{}, &models.Task{})
	if err != nil {
		log.Fatal("Ошибка миграции: ", err)
	}

	log.Println("Успешное подключение к PostgreSQL и миграция!")
	DB = database
}
