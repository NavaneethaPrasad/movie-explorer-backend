package routes

import (
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/handlers"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	router := gin.Default()

	authHandler := handlers.NewAuthHandler()
	movieHandler := handlers.NewMovieHandler()
	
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

	router.POST(
		"/movies",
		middleware.AuthMiddleware(),
		middleware.RequireRole("ADMIN"),
		movieHandler.CreateMovie,
	)

	router.GET(
		"/movies",
		middleware.AuthMiddleware(),
		movieHandler.GetMovies,
	)

	auth := router.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	router.GET(
		"/movies/:id",
		middleware.AuthMiddleware(),
		movieHandler.GetMovieByID,
	)

	router.PUT(
		"/movies/:id",
		middleware.AuthMiddleware(),
		middleware.RequireRole("ADMIN"),
		movieHandler.UpdateMovie,
	)


	router.DELETE(
		"/movies/:id",
		middleware.AuthMiddleware(),
		middleware.RequireRole("ADMIN"),
		movieHandler.DeleteMovie,
	)
	return router
}