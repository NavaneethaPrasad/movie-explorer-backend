package routes

import (
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/handlers"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	router.GET("/health", handlers.HealthCheck)

	return router
}