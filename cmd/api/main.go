package main

import (
	"log"

	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/config"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/routes"
	"github.com/spf13/viper"
)

func main() {

	config.LoadConfig()

	config.ConnectDatabase()

	config.RunMigrations()

	router := routes.SetupRouter()

	log.Printf("Server running on port %s", viper.GetString("APP_PORT"))

	if err := router.Run(":" + viper.GetString("APP_PORT")); err != nil {
		log.Fatal(err)
	}
}