package routes

import (
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/handlers"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	authHandler := handlers.NewAuthHandler()
	
	router.GET(
		"/health",
		middleware.AuthMiddleware(),
		handlers.HealthCheck,
	)

	router.GET(
		"/profile",
		middleware.AuthMiddleware(),
		authHandler.GetProfile,
	)

	router.GET(
	"/admin",
	middleware.AuthMiddleware(),
	middleware.RequireRole("ADMIN"),
	handlers.AdminDashboard,
)

	auth := router.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	return router
}