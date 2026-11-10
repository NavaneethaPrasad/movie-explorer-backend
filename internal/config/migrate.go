package config

import (
	"log"

	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/models"
)

func RunMigrations() {
	err := DB.AutoMigrate(
		&models.User{},
	)

	if err != nil {
		log.Fatal("Migration failed: ", err)
	}

	log.Println("Database migrated successfully")
}