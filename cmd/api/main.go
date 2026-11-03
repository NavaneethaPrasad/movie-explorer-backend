package main

import (
	"fmt"

	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/config"
)

func main() {

	config.LoadConfig()

	config.ConnectDatabase()

	fmt.Println("Movie Explorer Backend Started")
}