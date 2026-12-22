package handlers

import (
	"net/http"

	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/dto"
	"github.com/NavaneethaPrasad/movie-explorer-backend/internal/services"
	"github.com/gin-gonic/gin"
)

type GenreHandler struct {
	genreService *services.GenreService
}

func NewGenreHandler() *GenreHandler {
	return &GenreHandler{
		genreService: services.NewGenreService(),
	}
}

// POST /genres
func (h *GenreHandler) CreateGenre(c *gin.Context) {
	var req dto.CreateGenreRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	genre, err := h.genreService.Create(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Genre created successfully",
		"data":    genre,
	})
}

// GET /genres
func (h *GenreHandler) GetGenres(c *gin.Context) {

	genres, err := h.genreService.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"count":   len(genres),
		"data":    genres,
	})
}

// PUT /genres/:id
func (h *GenreHandler) UpdateGenre(c *gin.Context) {

	id := c.Param("id")

	var req dto.UpdateGenreRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	genre, err := h.genreService.Update(id, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Genre updated successfully",
		"data":    genre,
	})
}

// DELETE /genres/:id
func (h *GenreHandler) DeleteGenre(c *gin.Context) {

	id := c.Param("id")

	err := h.genreService.Delete(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Genre not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Genre deleted successfully",
	})
}