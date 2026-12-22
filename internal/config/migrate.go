package config

import (
	"log"

	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/models"
)

func RunMigrations() {
	err := DB.AutoMigrate(
		&models.User{},
		&models.Movie{},
		&models.Genre{},
		&models.Person{},
		&models.Role{},
		&models.MovieGenre{},
		&models.MoviePerson{},
		&models.Review{},
	)

	if err != nil {
		log.Fatal("Migration failed: ", err)
	}

	log.Println("Database migrated successfully")
}