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
	genreHandler := handlers.NewGenreHandler()
	personHandler := handlers.NewPersonHandler()
	movieGenreHandler := handlers.NewMovieGenreHandler()
	moviePersonHandler := handlers.NewMoviePersonHandler()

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

	movies := router.Group("/movies")
	movies.Use(middleware.AuthMiddleware())
	{
		// Anyone logged in
		movies.GET("", movieHandler.GetMovies)
		movies.GET("/:id", movieHandler.GetMovieByID)

		// Admin only
		movies.POST("", middleware.RequireRole("ADMIN"), movieHandler.CreateMovie)
		movies.PUT("/:id", middleware.RequireRole("ADMIN"), movieHandler.UpdateMovie)
		movies.DELETE("/:id", middleware.RequireRole("ADMIN"), movieHandler.DeleteMovie)

		// Assign genres to a movie
		movies.POST("/:id/genres",
			middleware.RequireRole("ADMIN"),
			movieGenreHandler.AssignGenres,
		)

		movies.POST("/:id/people",
			middleware.RequireRole("ADMIN"),
			moviePersonHandler.AssignPerson,
		)
	}

	genre := router.Group("/genres")
	genre.Use(middleware.AuthMiddleware())
	{
		genre.GET("", genreHandler.GetGenres)

		genre.POST("", middleware.RequireRole("ADMIN"), genreHandler.CreateGenre)
		genre.PUT("/:id", middleware.RequireRole("ADMIN"), genreHandler.UpdateGenre)
		genre.DELETE("/:id", middleware.RequireRole("ADMIN"), genreHandler.DeleteGenre)
	}

	people := router.Group("/people")
	people.Use(middleware.AuthMiddleware())
	{
		people.GET("", personHandler.GetPeople)

		people.POST("", middleware.RequireRole("ADMIN"), personHandler.CreatePerson)
		people.PUT("/:id", middleware.RequireRole("ADMIN"), personHandler.UpdatePerson)
		people.DELETE("/:id", middleware.RequireRole("ADMIN"), personHandler.DeletePerson)
	}
	return router
}