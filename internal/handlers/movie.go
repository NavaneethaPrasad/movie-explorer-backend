package handlers

import (
	"net/http"

	"strconv"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/dto"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/services"
	"github.com/gin-gonic/gin"
)

type MovieHandler struct {
	movieService *services.MovieService
}

func NewMovieHandler() *MovieHandler {
	return &MovieHandler{
		movieService: services.NewMovieService(),
	}
}

func (h *MovieHandler) CreateMovie(c *gin.Context) {

	var request dto.CreateMovieRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	movie, err := h.movieService.Create(request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Movie created successfully",
		"data":    movie,
	})
}

func (h *MovieHandler) GetMovies(c *gin.Context) {

	search := c.DefaultQuery("search", "")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}

	if limit < 1 {
		limit = 10
	}

	movies, total, err := h.movieService.GetAll(search, page, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"page":    page,
		"limit":   limit,
		"total":   total,
		"count":   len(movies),
		"data":    movies,
	})
}

func (h *MovieHandler) GetMovieByID(c *gin.Context) {

	id := c.Param("id")

	movie, err := h.movieService.GetMovieDetails(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Movie not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    movie,
	})
}

func (h *MovieHandler) UpdateMovie(c *gin.Context) {

	id := c.Param("id")

	var request dto.UpdateMovieRequest

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	movie, err := h.movieService.Update(id, request)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Movie updated successfully",
		"data":    movie,
	})
}

func (h *MovieHandler) DeleteMovie(c *gin.Context) {

	id := c.Param("id")

	err := h.movieService.Delete(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Movie not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Movie deleted successfully",
	})
}